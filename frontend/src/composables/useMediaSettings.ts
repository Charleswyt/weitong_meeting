import { ref, computed, toRef } from 'vue'
import { clientPrefs } from '@/utils/clientPrefs'
import type { UserSettingsVo } from '@/api/settings'
import { getPreferences, updatePreferences } from '@/api/settings'
import { createBgBlurTrack, type BgBlurSession } from '@/utils/bgBlur'
import { shouldSkipGpuFx } from '@/utils/deviceCapability'
import {
  createVideoEnhanceTrack,
  saveVideoEnhanceEnabled,
  type VideoEnhanceSession,
} from '@/utils/videoEnhance'
import { BG_BLUR_AVAILABLE } from '@/utils/virtualBackground'
import {
  isHandheld,
  keepLoudspeakerOnHandheld,
  setMicCaptureActive,
} from '@/utils/playbackOutput'

// 全局共享的偏好与设备状态：设置页写入、会议页读取，只此一处枚举设备。
const prefs = ref<UserSettingsVo | null>(null)
const videoEnhanceEnabled = toRef(clientPrefs, 'videoEnhance')
const devices = ref<{
  cameras: MediaDeviceInfo[]
  microphones: MediaDeviceInfo[]
  speakers: MediaDeviceInfo[]
}>({ cameras: [], microphones: [], speakers: [] })
const permissionGranted = ref(false)
const error = ref('')
// 最近一次**实际采集**的结论（按设备分开，短词，给侧栏设备状态卡用）。
// 枚举到设备不等于采得到：实测 2026-09-28 Edge 上预览区报「被其它程序占用」，
// 而侧栏同时显示"正常"，两处自相矛盾 —— 面板那侧原先只看枚举结果，没有采集这个真源。
const captureIssue = ref<{ camera: string; mic: string }>({ camera: '', mic: '' })
/** 侧栏设备卡用：区分「浏览器已拒」与「尚未询问 / 已授但本页还没拿到 label」。 */
const mediaAccess = ref<{ camera: 'unknown' | 'granted' | 'denied' | 'prompt'; mic: 'unknown' | 'granted' | 'denied' | 'prompt' }>({
  camera: 'unknown',
  mic: 'unknown',
})
let loadInFlight: Promise<UserSettingsVo | null> | null = null
let preferencesSession: string | null = null

function currentPreferencesSession() {
  const session = localStorage.getItem('weitong.token')
  if (session !== preferencesSession) {
    preferencesSession = session
    prefs.value = null
    loadInFlight = null
    serverDeviceIds = null
  }
  return session
}

// 麦克风/摄像头/扬声器的 deviceId 只在「这一台设备的这个浏览器」里有效。
// 后端那一行是按账号存的，手机读到的是笔记本上的 id，套上来麦会采空、声音会送到不存在的喇叭。
// 所以设备号留在本机；写回后端时原样放回，避免这台手机把另一台机器的选择清掉。
const LOCAL_DEVICES_KEY = 'weitong.localDevices'
let serverDeviceIds: { camera: string; mic: string; speaker: string } | null = null

function readLocalDevices(): { camera: string; mic: string; speaker: string } {
  try {
    const raw = JSON.parse(localStorage.getItem(LOCAL_DEVICES_KEY) || '')
    return { camera: String(raw?.camera || ''), mic: String(raw?.mic || ''), speaker: String(raw?.speaker || '') }
  } catch {
    return { camera: '', mic: '', speaker: '' }
  }
}

function writeLocalDevices(d: { camera: string; mic: string; speaker: string }) {
  try {
    localStorage.setItem(LOCAL_DEVICES_KEY, JSON.stringify(d))
  } catch { /* 隐私模式写不进时，这一场仍用内存里的选择 */ }
}

async function bindDevicesToThisMachine(vo: UserSettingsVo): Promise<UserSettingsVo> {
  if (!serverDeviceIds) {
    serverDeviceIds = {
      camera: vo.cameraDeviceId || '',
      mic: vo.microphoneDeviceId || '',
      speaker: vo.speakerDeviceId || '',
    }
  }
  const local = readLocalDevices()
  let list: MediaDeviceInfo[] = []
  try {
    list = await navigator.mediaDevices?.enumerateDevices() || []
  } catch { /* 枚举失败就不要拿别的机器的 id 凑 */ }
  const named = list.some((d) => d.deviceId && d.deviceId !== 'default')
  const present = (kind: MediaDeviceKind, id: string) =>
    !!id && list.some((d) => d.kind === kind && d.deviceId === id)
  const pick = (kind: MediaDeviceKind, serverId: string, localId: string) => {
    if (present(kind, localId)) return localId
    if (present(kind, serverId)) return serverId
    // 列表里没有的 id（别的电脑存下来的，或还没授权）一律不用。
    return ''
  }
  const camera = pick('videoinput', serverDeviceIds.camera, local.camera)
  const mic = pick('audioinput', serverDeviceIds.mic, local.mic)
  const speaker = pick('audiooutput', serverDeviceIds.speaker, local.speaker)
  const bound = { camera, mic, speaker }
  if (camera || mic || speaker || named) writeLocalDevices(bound)
  return { ...vo, cameraDeviceId: camera, microphoneDeviceId: mic, speakerDeviceId: speaker }
}


function isInsecureMediaContext(): boolean {
  if (typeof window === 'undefined') return false
  if (window.isSecureContext) return false
  const h = location.hostname
  return h !== 'localhost' && h !== '127.0.0.1' && h !== '[::1]'
}

async function queryMediaPermission(name: 'camera' | 'microphone'): Promise<'granted' | 'denied' | 'prompt' | 'unknown'> {
  try {
    const perms = navigator.permissions
    if (!perms?.query) return 'unknown'
    const status = await perms.query({ name } as PermissionDescriptor)
    if (status.state === 'granted' || status.state === 'denied' || status.state === 'prompt') return status.state
    return 'unknown'
  } catch {
    // Firefox 等对 camera/microphone 的 query 会抛错
    return 'unknown'
  }
}

/** 短暂 getUserMedia 再立刻停轨：刷新设备 label；已授权时不弹框，未授权时仅在 interactive 时弹。 */
async function probeTrack(kind: 'video' | 'audio'): Promise<'ok' | 'denied' | 'system' | 'missing' | 'busy' | 'fail'> {
  if (!navigator.mediaDevices?.getUserMedia) return 'fail'
  try {
    const stream = await navigator.mediaDevices.getUserMedia(
      kind === 'video' ? { video: true, audio: false } : { video: false, audio: true },
    )
    stream.getTracks().forEach((t) => t.stop())
    keepLoudspeakerOnHandheld()
    return 'ok'
  } catch (e: any) {
    const name = e?.name as string
    if (name === 'NotAllowedError' || name === 'SecurityError') {
      // Chromium 在 Windows「隐私 → 摄像头/麦克风 → 允许桌面应用访问」关闭时，报的是 "Permission denied by system"。
      // 与浏览器站点权限被禁分开，给用户的处理办法不同。
      return /system/i.test(String(e?.message || '')) ? 'system' : 'denied'
    }
    if (name === 'NotFoundError' || name === 'OverconstrainedError') return 'missing'
    if (name === 'NotReadableError' || name === 'AbortError') return 'busy'
    return 'fail'
  }
}

// 本场临时设备：只对这一场会议生效，不写 prefs、不进库（第 33 项）。
// 必须是模块级 —— 过渡页写入、会中页读取。留空表示沿用设置页保存的设备。
const sessionDevices = ref<{ camera: string; mic: string; speaker: string }>({ camera: '', mic: '', speaker: '' })

// 采集/播放真正该用的那份偏好 = 落库偏好。会话里某台设备留空，表示这次没另选，沿用设置页的值。
function effectivePrefs(): UserSettingsVo | null {
  if (!prefs.value) return null
  return {
    ...prefs.value,
    cameraDeviceId: sessionDevices.value.camera || prefs.value.cameraDeviceId,
    microphoneDeviceId: sessionDevices.value.mic || prefs.value.microphoneDeviceId,
    speakerDeviceId: sessionDevices.value.speaker || prefs.value.speakerDeviceId,
  }
}

export type MeetingMediaChange = 'video' | 'microphone' | 'speaker'

export function useMediaSettings() {
  const localStream = ref<MediaStream | null>(null)
  // 背景虚化降级时的中文原因，由页面就近展示；成功处理时保持为空。
  const bgBlurNotice = ref('')
  let captureTrack: MediaStreamTrack | undefined
  let enhanceSession: VideoEnhanceSession | null = null
  let blurSession: BgBlurSession | null = null
  let gpuFxGen = 0
  const processedVideoListeners = new Set<(stream: MediaStream) => void>()
  const mirrorStyle = computed(() => (prefs.value?.mirrorVideo ? 'row-reverse' : 'row'))

  /** 虚化/增强异步就绪后回调（入会可先推原始轨，再原地换轨） */
  function onProcessedLocalVideo(cb: (stream: MediaStream) => void): () => void {
    processedVideoListeners.add(cb)
    return () => processedVideoListeners.delete(cb)
  }

  function emitProcessedLocalVideo(stream: MediaStream) {
    for (const cb of processedVideoListeners) {
      try {
        cb(stream)
      } catch (e) {
        console.warn('[media] processed video listener failed', e)
      }
    }
  }

  async function applyGpuFxInBackground(
    rawStream: MediaStream,
    sourceTrack: MediaStreamTrack,
  ) {
    const gen = ++gpuFxGen
    const skipGpuFx = isHandheld() || shouldSkipGpuFx()
    if (skipGpuFx) {
      if (prefs.value?.vbMode === 'blur' && !bgBlurNotice.value) {
        bgBlurNotice.value = '当前设备已跳过背景虚化，以保障会中流畅'
      }
      return
    }

    let currentVideo: MediaStreamTrack = sourceTrack
    blurSession?.dispose()
    blurSession = null
    enhanceSession?.dispose()
    enhanceSession = null

    if (videoEnhanceEnabled.value) {
      try {
        const enhanced = await createVideoEnhanceTrack(currentVideo, {
          fps: prefs.value?.videoMaxFps,
        })
        if (gen !== gpuFxGen) {
          enhanced?.dispose()
          return
        }
        if (enhanced) {
          enhanceSession = enhanced
          currentVideo = enhanced.track
        }
      } catch {
        /* GPU 处理失败时无感回退原始轨道 */
      }
    }

    const wantBlur = BG_BLUR_AVAILABLE && prefs.value?.vbMode === 'blur'
    if (wantBlur) {
      try {
        const session = await createBgBlurTrack(currentVideo, {
          fps: prefs.value?.videoMaxFps,
          onDegrade: (reason) => {
            bgBlurNotice.value = reason
          },
        })
        if (gen !== gpuFxGen) {
          session?.dispose()
          return
        }
        if (session) {
          blurSession = session
          currentVideo = session.track
        } else if (!bgBlurNotice.value) {
          bgBlurNotice.value = '背景虚化未生效，已按原始画面继续'
        }
      } catch {
        bgBlurNotice.value = '背景虚化初始化异常，已按原始画面继续'
      }
    }

    if (gen !== gpuFxGen) return
    if (!currentVideo || currentVideo === sourceTrack) return
    // 仍是这次采集的源轨才换；stopPreview 后 sourceTrack 会 ended
    if (captureTrack !== sourceTrack || sourceTrack.readyState !== 'live') return

    const outStream = new MediaStream([
      currentVideo,
      ...rawStream.getAudioTracks().filter((t) => t.readyState === 'live'),
    ])
    localStream.value = outStream
    emitProcessedLocalVideo(outStream)
  }

  function setVideoEnhance(on: boolean) {
    saveVideoEnhanceEnabled(on)
  }

  async function loadPreferences(force = false) {
    const session = currentPreferencesSession()
    if (loadInFlight) return loadInFlight
    if (prefs.value && !force) return prefs.value
    loadInFlight = getPreferences()
      .then(async (res) => {
        if (currentPreferencesSession() !== session) return null
        prefs.value = res.data ? await bindDevicesToThisMachine(res.data) : null
        // 旧版设置页只写 bgBlur；读到它而 vbMode 还是 off 时按 blur 迁移一次。
        // 只改内存：下次保存由 savePreferences 把镜像同步回库。
        if (
          prefs.value &&
          prefs.value.bgBlur &&
          prefs.value.vbMode === 'off' &&
          !shouldSkipGpuFx()
        ) {
          prefs.value.vbMode = 'blur'
        }
        if (prefs.value && shouldSkipGpuFx() && prefs.value.vbMode === 'blur') {
          prefs.value.vbMode = 'off'
          bgBlurNotice.value = '当前设备已关闭背景虚化，以保障会中流畅'
        }
        return prefs.value
      })
      .catch(() => {
        if (currentPreferencesSession() === session) prefs.value = null
        return null
      })
      .finally(() => {
        if (preferencesSession === session) loadInFlight = null
      })
    return loadInFlight
  }

  async function savePreferences(next: UserSettingsVo, alignSessionDevices = true) {
    // bgBlur 是旧开关的兼容镜像：判生效只看 vbMode，落库时把镜像同步过去。
    const session = currentPreferencesSession()
    const localDevices = {
      camera: next.cameraDeviceId || '',
      mic: next.microphoneDeviceId || '',
      speaker: next.speakerDeviceId || '',
    }
    writeLocalDevices(localDevices)
    // 设备号不进账号级设置：那一列换一台机器就失效，写进去会把另一台电脑的选择盖掉。
    const payload = {
      ...next,
      bgBlur: next.vbMode === 'blur',
      cameraDeviceId: serverDeviceIds?.camera ?? next.cameraDeviceId,
      microphoneDeviceId: serverDeviceIds?.mic ?? next.microphoneDeviceId,
      speakerDeviceId: serverDeviceIds?.speaker ?? next.speakerDeviceId,
    }
    await updatePreferences(payload)
    if (currentPreferencesSession() !== session) return
    prefs.value = { ...payload, cameraDeviceId: localDevices.camera, microphoneDeviceId: localDevices.mic, speakerDeviceId: localDevices.speaker }
    // 显式保存过一次就把临时设备对齐到这台机器刚选的值。
    // 只改非设备项时传 false，别把预检页的临时设备覆盖掉。
    if (alignSessionDevices) {
      sessionDevices.value = { camera: localDevices.camera, mic: localDevices.mic, speaker: localDevices.speaker }
    }
  }

  // 标签与 deviceId 只有在拿到过一次采集权限后才可信，所以先探一次再枚举。
  async function enumerateDevices() {
    if (!navigator.mediaDevices?.enumerateDevices) {
      error.value = '浏览器不支持设备枚举'
      return
    }
    try {
      const list = await navigator.mediaDevices.enumerateDevices()
      devices.value = {
        cameras: list.filter((d) => d.kind === 'videoinput'),
        microphones: list.filter((d) => d.kind === 'audioinput'),
        speakers: list.filter((d) => d.kind === 'audiooutput'),
      }
      error.value = ''
    } catch (e: any) {
      permissionGranted.value = false
      // 只映射到本域中文：DOMException 原文（如 "Permission denied"）对用户没有可操作性。
      if (e?.name === 'NotAllowedError') {
        error.value = '未获得摄像头/麦克风权限'
      } else {
        console.warn('[media] 设备枚举失败', e?.name, e?.message)
        error.value = '读不到设备列表，稍后重试'
      }
    }
  }

  // refreshDeviceCounts 只数设备、不请求权限（不 getUserMedia），供侧栏设备状态面板静默展示。
  // 未授权时 enumerateDevices 仍返回设备条目（label 为空），足以判断"有没有"这类设备。
  async function refreshDeviceCounts() {
    if (!navigator.mediaDevices?.enumerateDevices) {
      error.value = '浏览器不支持设备枚举'
      return
    }
    try {
      const list = await navigator.mediaDevices.enumerateDevices()
      devices.value = {
        cameras: list.filter((d) => d.kind === 'videoinput'),
        microphones: list.filter((d) => d.kind === 'audioinput'),
        speakers: list.filter((d) => d.kind === 'audiooutput'),
      }
    } catch {
      /* 静默失败：面板保持"未检测到"，不打扰用户 */
    }
  }

  /**
   * 侧栏设备状态检测。
   * - interactive=false（进页）：已授权则静默取流刷新 label；未询问不弹框，文案用「待授权」而非误报「未授权」。
   * - interactive=true（点检测）：主动请求权限，用户可在地址栏放行后变成「正常」。
   */
  async function checkDeviceAccess(opts?: { interactive?: boolean }) {
    const interactive = !!opts?.interactive
    if (isInsecureMediaContext()) {
      mediaAccess.value = { camera: 'denied', mic: 'denied' }
      captureIssue.value = { camera: '需加密连接', mic: '需加密连接' }
      await refreshDeviceCounts()
      return
    }

    const camQ = await queryMediaPermission('camera')
    const micQ = await queryMediaPermission('microphone')
    mediaAccess.value = {
      camera: camQ === 'unknown' ? 'prompt' : camQ,
      mic: micQ === 'unknown' ? 'prompt' : micQ,
    }

    // 仅「已授权」或用户点检测时取流：未询问时进页不弹框；Permissions API 不可用时也等用户点检测。
    if (interactive) {
      captureIssue.value = { camera: '', mic: '' }
    }
    const probeCam = interactive || camQ === 'granted'
    const probeMic = interactive || micQ === 'granted'

    // 串行探两路：并发时一路 NotAllowed 会把另一路也带坏（见 startPreview 注释）。
    if (probeCam) {
      const r = await probeTrack('video')
      if (r === 'ok') mediaAccess.value = { ...mediaAccess.value, camera: 'granted' }
      else if (r === 'denied') mediaAccess.value = { ...mediaAccess.value, camera: 'denied' }
      else if (r === 'system') {
        mediaAccess.value = { ...mediaAccess.value, camera: 'denied' }
        captureIssue.value = { ...captureIssue.value, camera: '系统已禁止' }
      }
      else if (r === 'busy') captureIssue.value = { ...captureIssue.value, camera: '被占用' }
      else if (r === 'missing') captureIssue.value = { ...captureIssue.value, camera: '未检测到' }
    }
    if (probeMic) {
      const r = await probeTrack('audio')
      if (r === 'ok') mediaAccess.value = { ...mediaAccess.value, mic: 'granted' }
      else if (r === 'denied') mediaAccess.value = { ...mediaAccess.value, mic: 'denied' }
      else if (r === 'system') {
        mediaAccess.value = { ...mediaAccess.value, mic: 'denied' }
        captureIssue.value = { ...captureIssue.value, mic: '系统已禁止' }
      }
      else if (r === 'busy') captureIssue.value = { ...captureIssue.value, mic: '被占用' }
      else if (r === 'missing') captureIssue.value = { ...captureIssue.value, mic: '未检测到' }
    }

    if (mediaAccess.value.camera === 'granted' || mediaAccess.value.mic === 'granted') {
      permissionGranted.value = true
    }
    // 清掉「需加密连接」这类仅上下文导致的旧文案（真正占用/缺失上面已写入）
    if (mediaAccess.value.camera === 'granted' && captureIssue.value.camera === '需加密连接') {
      captureIssue.value = { ...captureIssue.value, camera: '' }
    }
    if (mediaAccess.value.mic === 'granted' && captureIssue.value.mic === '需加密连接') {
      captureIssue.value = { ...captureIssue.value, mic: '' }
    }

    await enumerateDevices()
    // 有的浏览器 Permissions 报 unknown，但 enumerate 已带回 label → 视为已授权。
    if (devices.value.cameras.some((d) => d.label)) {
      mediaAccess.value = { ...mediaAccess.value, camera: 'granted' }
      permissionGranted.value = true
    }
    if (devices.value.microphones.some((d) => d.label)) {
      mediaAccess.value = { ...mediaAccess.value, mic: 'granted' }
      permissionGranted.value = true
    }
  }

  async function startPreview(opts?: { audioOnly?: boolean }): Promise<MediaStream | null> {
    if (!navigator.mediaDevices?.getUserMedia) {
      error.value = '该浏览器不支持采集，请换 Edge 或 Chrome'
      captureIssue.value = { camera: '不支持', mic: '不支持' }
      return null
    }
    stopPreview()
    bgBlurNotice.value = ''
    const audioOnly = !!opts?.audioOnly
    const prefsNow = effectivePrefs()
    try {
      // 麦克风单独开。和摄像头绑在同一次 getUserMedia 里时，Windows 上指定任意已检测到的
      // 麦克风会返回一条 live、但样本全是 0 的音轨，云端转录就一直判成没有声音。
      const audioTrack = await acquireMicrophoneTrack(prefsNow)
      let videoTracks: MediaStreamTrack[] = []
      let videoError: unknown = null
      if (!audioOnly) {
        try {
          const videoStream = await navigator.mediaDevices.getUserMedia({
            video: buildVideoConstraints(prefsNow),
            audio: false,
          })
          videoTracks = videoStream.getVideoTracks()
        } catch (e) {
          videoError = e
          try {
            const videoStream = await navigator.mediaDevices.getUserMedia({ video: true, audio: false })
            videoTracks = videoStream.getVideoTracks()
            videoError = null
          } catch (e2) {
            videoError = e2
          }
        }
      }
      if (!audioTrack && videoTracks.length === 0) {
        throw videoError || lastMicOpenError || new DOMException('没有可用的麦克风', 'NotFoundError')
      }
      const stream = new MediaStream([...videoTracks, ...(audioTrack ? [audioTrack] : [])])
      permissionGranted.value = true
      // 成功一次就要把上一次的失败文案清掉：error 是跨页面复用的单例，
      // 预检页失败、换个设备重试成功后，会中页还会把那句「未获得摄像头/麦克风权限」当成现状显示出来。
      error.value = ''
      captureIssue.value = {
        camera: audioOnly ? '未开启' : videoTracks.length ? '' : shortCaptureIssue(videoError),
        mic: audioTrack ? '' : shortCaptureIssue(lastMicOpenError),
      }
      await enumerateDevices()
      // 先标记采麦中再调外放：否则 Android Chrome 会用 playback 把刚采到的麦掐成全 0。
      setMicCaptureActive(!!audioTrack)
      keepLoudspeakerOnHandheld()
      if (prefs.value) prefs.value = await bindDevicesToThisMachine(prefs.value)

      // 先交出原始流，立刻出画/可推流；虚化与增强在后台叠好再换轨，避免 MediaPipe 冷启动卡住首帧。
      captureTrack = stream.getVideoTracks()[0]
      localStream.value = stream
      if (!audioOnly && captureTrack) {
        void applyGpuFxInBackground(stream, captureTrack)
      }
      return stream
    } catch (e: any) {
      // 合并请求失败说明不了是哪一台设备坏：逐台**串行**各采一次，采得到的那一路就留下来用。
      // 串行不是保守写法：实测并发采两路时，摄像头那路失败会把麦克风那路一起带成 NotAllowedError，
      // 于是侧栏写「麦克风 未授权」—— 而单独采麦克风 41ms 就出流（09-29 Edge，权限其实是 granted）。
      const legs = await captureAvailableLegs(effectivePrefs())
      if (!legs.stream) {
        error.value =
          typeof window !== 'undefined' && !window.isSecureContext
            ? '当前是 http 局域网地址，浏览器可能禁止麦克风/摄像头；请改用 https 或本机 localhost'
            : describeMediaError(e)
        captureIssue.value = legs.issue
        return null
      }
      // 只有一台设备可用也要能入会：这不是"进不去"，所以 error 留空；
      // 缺的那一路由调用方按轨道实有无关掉意图位，并把 legs.issue 说给用户听。
      error.value = ''
      permissionGranted.value = true
      captureIssue.value = legs.issue
      captureTrack = legs.stream.getVideoTracks()[0]
      localStream.value = legs.stream
      await enumerateDevices()
      return legs.stream
    }
  }

  function stopPreview(stream?: MediaStream | null) {
    // 先停处理会话（虚化 → 降噪增强 → 源轨道），再停对外可见的轨道。
    gpuFxGen += 1
    blurSession?.dispose()
    blurSession = null
    enhanceSession?.dispose()
    enhanceSession = null
    captureTrack = undefined
    const target = stream || localStream.value
    target?.getTracks().forEach((t) => t.stop())
    if (!stream || stream === localStream.value) localStream.value = null
    setMicCaptureActive(false)
  }

  // applyAudioGraph 把 micVolume/autoGain/noiseSuppression 真正接到链路上：
  // 采集 → 降噪由浏览器做，音量走 GainNode，输出经 AnalyserNode 供讲话检测复用。
  function applyAudioGraph(stream: MediaStream, ctx: AudioContext): { source: MediaStreamAudioSourceNode; gain: GainNode; analyser: AnalyserNode } {
    const source = ctx.createMediaStreamSource(stream)
    const gain = ctx.createGain()
    const analyser = ctx.createAnalyser()
    analyser.fftSize = 512
    gain.gain.value = (prefs.value?.micVolume ?? 80) / 100
    source.connect(gain)
    gain.connect(analyser)
    return { source, gain, analyser }
  }

  // setElementSink 切换远端播放元素的输出设备（Chrome/Edge 支持 setSinkId）。
  async function setElementSink(els: (HTMLMediaElement | null | undefined)[], deviceId: string) {
    for (const el of els) {
      if (!el) continue
      const withSink = el as HTMLMediaElement & { setSinkId?: (id: string) => Promise<void> }
      if (typeof withSink.setSinkId !== 'function') continue
      try {
        await withSink.setSinkId(deviceId)
      } catch {
        /* 设备可能已拔出，保持默认输出 */
      }
    }
  }

  // applyVirtualBackground 只负责镜像 —— 虚化已是轨道级处理，叠在元素上反而会把人一起糊掉。
  function applyVirtualBackground(el: HTMLVideoElement | null) {
    if (!el) return
    el.style.transform = prefs.value?.mirrorVideo ? 'scaleX(-1)' : ''
  }

  return {
    prefs,
    localStream,
    devices,
    permissionGranted,
    mediaAccess,
    error,
    captureIssue,
    bgBlurNotice,
    videoEnhanceEnabled,
    setVideoEnhance,
    // Undefined selects the unprocessed sender’s media-source counter.
    capturedCameraTrack: () => captureTrack,
    physicalCameraFrames: () => blurSession?.sourceFrames() ?? enhanceSession?.sourceFrames(),
    mirrorStyle,
    loadPreferences,
    savePreferences,
    enumerateDevices,
    refreshDeviceCounts,
    checkDeviceAccess,
    startPreview,
    onProcessedLocalVideo,
    stopPreview,
    applyVirtualBackground,
    applyAudioGraph,
    setElementSink,
    sessionDevices,
    effectivePrefs,
  }
}

// describeMediaError 把 getUserMedia 的 DOMException 翻成可操作的中文提示。
// 关键区分：NotAllowedError=权限被拒；NotReadableError=权限已给但设备被其它应用/标签占用。
function describeMediaError(e: any): string {
  switch (e?.name) {
    case 'NotAllowedError':
    case 'SecurityError':
      return '没有摄像头/麦克风权限，请在地址栏放行'
    case 'NotFoundError':
    case 'OverconstrainedError':
      return '没有可用的摄像头/麦克风，请在设置里更换'
    case 'NotReadableError':
      return '摄像头/麦克风被占用，关掉占用它的软件或标签页'
    default:
      // 原始 name/message 只进控制台：DOMException 的英文原文对用户不可操作（第 34 项）。
      console.warn('[media] 未识别的采集错误', e?.name, e?.message)
      return '摄像头/麦克风开不了，请重试'
  }
}

// shortCaptureIssue 是同一件事的短词版：侧栏设备状态卡那一行放不下长句，
// 但必须和预览区的结论同源 —— 否则会出现"预览说被占用、侧栏说正常"的自相矛盾。
function shortCaptureIssue(e: any): string {
  switch (e?.name) {
    case 'NotAllowedError':
    case 'SecurityError':
      return '未授权'
    case 'NotFoundError':
    case 'OverconstrainedError':
      return '不可用'
    case 'NotReadableError':
      return '被占用'
    default:
      return '采集失败'
  }
}

/**
 * 合并采集失败后的逐台补救：**串行**各采一路，采到的留下、采不到的记下短词原因。
 * 返回的流里只有真正采到的那些轨 —— 调用方要按轨道实有与否决定意图位，不能假设两路都在。
 * 麦克风先按用户指定的设备采；采不到或拿到静音轨时再退到系统默认设备。
 */
async function captureAvailableLegs(p: UserSettingsVo | null): Promise<{
  stream: MediaStream | null
  issue: { camera: string; mic: string }
}> {
  const issue = { camera: '', mic: '' }
  const tracks: MediaStreamTrack[] = []
  const one = async (
    label: 'camera' | 'mic',
    preferred: MediaStreamConstraints,
    fallback: MediaStreamConstraints,
  ) => {
    try {
      const s = await navigator.mediaDevices.getUserMedia(preferred)
      tracks.push(...s.getTracks())
      return
    } catch (e: any) {
      try {
        const s = await navigator.mediaDevices.getUserMedia(fallback)
        tracks.push(...s.getTracks())
      } catch (e2: any) {
        issue[label] = shortCaptureIssue(e2?.name ? e2 : e)
      }
    }
  }
  await one('camera', { video: buildVideoConstraints(p) }, { video: true })
  const mic = await acquireMicrophoneTrack(p)
  if (mic) tracks.push(mic)
  else issue.mic = shortCaptureIssue(lastMicOpenError)
  keepLoudspeakerOnHandheld()
  return { stream: tracks.length ? new MediaStream(tracks) : null, issue }
}

function pinnedMicId(id?: string | null): string {
  // 「default / communications」不是一只真实麦克风。拿它们去钉设备时，
  // Chrome 会开出一条没有样本的轨。
  if (!id || id === 'default' || id === 'communications') return ''
  return id
}

let meterCtx: AudioContext | null = null
const audibleMics = new WeakSet<MediaStreamTrack>()
const measuredMics = new WeakSet<MediaStreamTrack>()

function audioContextCtor(): typeof AudioContext | null {
  if (typeof window === 'undefined') return null
  return window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext || null
}

/** 在点击的同步段唤醒音频图。等过了 await 再 resume，浏览器会拒绝，分析读数就一直是静音。 */
export function primeMicrophoneMeter() {
  const Ctor = audioContextCtor()
  if (!Ctor) return
  if (!meterCtx || meterCtx.state === 'closed') {
    try {
      meterCtx = new Ctor()
    } catch {
      return
    }
  }
  if (meterCtx.state === 'suspended') void meterCtx.resume().catch(() => undefined)
}

export function sharedMicrophoneMeter(): AudioContext | null {
  primeMicrophoneMeter()
  return meterCtx
}

export function microphoneMeterRunning(): boolean {
  return meterCtx?.state === 'running'
}

/** 等音频图真正跑起来。resume 是异步的，刚调用时 state 往往还是 suspended。 */
export async function wakeMicrophoneMeter(): Promise<boolean> {
  primeMicrophoneMeter()
  if (!meterCtx) return false
  if (meterCtx.state !== 'running') {
    try {
      await meterCtx.resume()
    } catch {
      /* 没有用户手势时会被拒绝 */
    }
  }
  return meterCtx.state === 'running'
}

export function micTrackAudible(track: MediaStreamTrack | null | undefined): boolean {
  return !!track && audibleMics.has(track)
}

/** 已经量过、确定没有噪声底的轨。量不到（音频图还没醒）的不算。 */
export function micTrackMeasured(track: MediaStreamTrack | null | undefined): boolean {
  return !!track && measuredMics.has(track)
}

function buildAudioConstraints(p: UserSettingsVo | null): MediaTrackConstraints {
  const id = pinnedMicId(p?.microphoneDeviceId)
  // deviceId 用 ideal：exact 会在设备号过期时直接让开麦失败。
  // 回声消除、降噪、自动增益也只用 ideal。写成必选布尔值时，Windows 上指定麦克风
  // 会交回一条没有样本的轨，转录就一直认为没有声音。不强制单声道。
  return {
    ...(id ? { deviceId: { ideal: id } } : {}),
    echoCancellation: { ideal: true },
    noiseSuppression: { ideal: p?.noiseSuppression ?? true },
    autoGainControl: { ideal: p?.autoGain ?? true },
  }
}

let lastMicOpenError: unknown = null

function buildVideoConstraints(p: UserSettingsVo | null): MediaTrackConstraints {
  const video: MediaTrackConstraints = {}
  if (p?.cameraDeviceId) video.deviceId = { ideal: p.cameraDeviceId }
  if (p) {
    const r = p.videoResolution
    if (r === '1080p') {
      video.width = { ideal: 1920 }
      video.height = { ideal: 1080 }
    } else if (r === '720p') {
      video.width = { ideal: 1280 }
      video.height = { ideal: 720 }
    } else if (r === '480p') {
      video.width = { ideal: 854 }
      video.height = { ideal: 480 }
    }
    video.frameRate = { ideal: p.videoMaxFps, max: p.videoMaxFps }
  } else {
    // 偏好未加载时默认请求 720p，避免浏览器回落到 640×480。
    video.width = { ideal: 1280 }
    video.height = { ideal: 720 }
  }
  return video
}

/** 手持设备前后镜头。不沿用已记住的 deviceId，否则会钉死在前摄上。 */
export async function acquireFacingCamera(
  facing: 'user' | 'environment',
  p: UserSettingsVo | null,
): Promise<MediaStreamTrack | null> {
  if (!navigator.mediaDevices?.getUserMedia) return null
  const base = buildVideoConstraints(p)
  delete base.deviceId
  const take = async (video: MediaTrackConstraints) => {
    const stream = await navigator.mediaDevices.getUserMedia({ video, audio: false })
    const track = stream.getVideoTracks()[0]
    if (!track) {
      stream.getTracks().forEach((t) => t.stop())
      return null
    }
    stream.getTracks().forEach((t) => {
      if (t !== track) t.stop()
    })
    return track
  }
  try {
    return await take({ ...base, facingMode: { exact: facing } })
  } catch {
    try {
      return await take({ ...base, facingMode: facing })
    } catch (e: any) {
      console.warn('[media] 切换镜头失败', e?.name, e?.message)
      return null
    }
  }
}

export type DualCameraTracks = {
  front: MediaStreamTrack
  rear: MediaStreamTrack
}

/**
 * 同时打开前后摄。任一失败则停掉已开的轨并返回 null（常见于 iOS 系统限制）。
 */
export async function acquireDualCameras(
  p: UserSettingsVo | null,
): Promise<DualCameraTracks | null> {
  const front = await acquireFacingCamera('user', p)
  if (!front) return null
  const rear = await acquireFacingCamera('environment', p)
  if (!rear) {
    try { front.stop() } catch { /* ignore */ }
    return null
  }
  return { front, rear }
}

function audioAttempts(p: UserSettingsVo | null): Array<MediaTrackConstraints | boolean> {
  const id = pinnedMicId(p?.microphoneDeviceId)
  // 先按设置页试麦的宽松约束开：只点设备、不写处理开关。
  // 处理开关写成约束时，Windows 上指定任意一只已检测到的麦克风，会交回一条 live 但全是 0 的轨。
  const bare: MediaTrackConstraints | boolean = id ? { deviceId: { ideal: id } } : true
  const raw: MediaTrackConstraints = {
    ...(id ? { deviceId: { ideal: id } } : {}),
    echoCancellation: false,
    noiseSuppression: false,
    autoGainControl: false,
  }
  const seen = new Set<string>()
  // 点了具体麦克风就只在这只上重试；audio: true（系统默认麦）只给没点名的人用。
  // 否则点名的那只环境很静时，最后一次 true 会拿到默认麦的有声轨顶替掉用户的选择。
  const list = id ? [bare, raw, buildAudioConstraints(p)] : [bare, raw, buildAudioConstraints(p), true]
  return list.filter((item) => {
    const key = JSON.stringify(item)
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
}

/**
 * 读这条轨有没有样本。返回 null 表示音频图还没跑起来，量不到，不能据此把轨丢掉。
 * 只量克隆。推流用的原轨一旦进了 AudioContext，回声消除会把说话声消掉。
 */
async function micSamplePeak(track: MediaStreamTrack): Promise<number | null> {
  const monitor = track.clone()
  try {
    return await readMicPeak(monitor)
  } finally {
    monitor.stop()
  }
}

async function readMicPeak(track: MediaStreamTrack): Promise<number | null> {
  primeMicrophoneMeter()
  const ctx = meterCtx
  if (!ctx) return null
  if (ctx.state !== 'running') {
    try {
      await ctx.resume()
    } catch {
      /* 没有用户手势时 resume 会被拒绝 */
    }
  }
  if (ctx.state !== 'running') return null
  const source = ctx.createMediaStreamSource(new MediaStream([track]))
  const analyser = ctx.createAnalyser()
  analyser.fftSize = 512
  const mute = ctx.createGain()
  mute.gain.value = 0
  source.connect(analyser)
  analyser.connect(mute)
  mute.connect(ctx.destination)
  const buf = new Uint8Array(analyser.fftSize)
  const deadline = performance.now() + 360
  let peak = 0
  try {
    while (performance.now() < deadline) {
      analyser.getByteTimeDomainData(buf)
      for (let i = 0; i < buf.length; i++) {
        const delta = Math.abs(buf[i] - 128)
        if (delta > peak) peak = delta
      }
      if (peak >= 2) break
      await new Promise((resolve) => window.setTimeout(resolve, 40))
    }
  } finally {
    source.disconnect()
    analyser.disconnect()
    mute.disconnect()
  }
  return peak
}

/** 仅补采麦克风（开麦时若流里没有 live 音轨）。不碰已有画面轨。 */
export async function acquireMicrophoneTrack(
  p: UserSettingsVo | null,
): Promise<MediaStreamTrack | null> {
  if (!navigator.mediaDevices?.getUserMedia) return null
  lastMicOpenError = null
  const tryOnce = async (constraints: MediaTrackConstraints | boolean) => {
    const s = await navigator.mediaDevices.getUserMedia({ audio: constraints, video: false })
    const t = s.getAudioTracks()[0]
    if (!t) {
      s.getTracks().forEach((x) => x.stop())
      return null
    }
    // 其它轨（若有）停掉，只交出这一条给调用方挂进现有流。
    // 不能用 track.muted 丢弃：刚打开的麦克风在出声前就是 muted，丢掉后开麦会报采集失败。
    s.getTracks().forEach((x) => {
      if (x !== t) x.stop()
    })
    return t
  }
  const attempts = audioAttempts(p)
  let fallback: MediaStreamTrack | null = null
  for (const constraints of attempts) {
    try {
      const track = await tryOnce(constraints)
      if (!track) continue
      const peak = await micSamplePeak(track)
      if (peak === null) {
        setMicCaptureActive(true)
        keepLoudspeakerOnHandheld()
        lastMicOpenError = null
        return track
      }
      measuredMics.add(track)
      if (peak >= 2) {
        audibleMics.add(track)
        setMicCaptureActive(true)
        keepLoudspeakerOnHandheld()
        lastMicOpenError = null
        fallback?.stop()
        return track
      }
      fallback?.stop()
      fallback = track
    } catch (e) {
      lastMicOpenError = e
    }
  }
  if (!fallback && pinnedMicId(p?.microphoneDeviceId)) {
    // 点名的那只彻底开不了（拔了/被占）才退到系统默认麦，总比没声音强。
    try {
      const track = await tryOnce(true)
      if (track) {
        setMicCaptureActive(true)
        keepLoudspeakerOnHandheld()
        lastMicOpenError = null
        return track
      }
    } catch (e) {
      lastMicOpenError = e
    }
  }
  if (fallback) {
    setMicCaptureActive(true)
    keepLoudspeakerOnHandheld()
    lastMicOpenError = null
    return fallback
  }
  const err = lastMicOpenError as { name?: string; message?: string } | null
  console.warn('[media] 补采麦克风失败', err?.name, err?.message)
  return null
}
