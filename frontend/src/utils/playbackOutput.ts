/**
 * 远端声音从哪只喇叭出来。这是本机的事：后端看不到这台手机的听筒和外放，
 * 也改不了浏览器的自动播放限制。
 *
 * 手机上只要 getUserMedia 开过麦，Chrome/Android 会切到通话模式，
 * <audio> 的声音进听筒。手机放在桌上就等于没声音。这里把手持设备默认改回外放。
 */
import { getSpeakerVolume } from '@/utils/audioRouting'

export type OutputRoute = 'loudspeaker' | 'earpiece' | 'headset'

type AudioSessionNav = Navigator & { audioSession?: { type: string } }

let route: OutputRoute = 'loudspeaker'
/** 会中是否正在采麦。Android Chrome 在 playback 会话下会把上行麦变成全 0。 */
let micCaptureActive = false
const blocked = new Set<HTMLMediaElement>()
const listeners = new Set<(blocked: boolean) => void>()

/** 没有悬停、主指针是触摸：手机和平板。触屏笔记本同时有精细指针，不走这条。 */
export function isHandheld(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false
  return window.matchMedia('(hover: none) and (pointer: coarse)').matches
}

export function outputRoute(): OutputRoute {
  return route
}

function emit() {
  const blockedNow = blocked.size > 0
  for (const fn of listeners) fn(blockedNow)
}

export function onPlaybackBlocked(fn: (blocked: boolean) => void): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

function applySession(next: OutputRoute) {
  const session = (navigator as AudioSessionNav).audioSession
  if (!session) return
  // auto = 交给系统：蓝牙或有线耳机插上后走耳机。
  // play-and-record = 通话模式，保留上行麦。
  // playback 在开麦时会把 Android/Chrome 上行掐成静音（手机说话、电脑无声）。
  if (next === 'headset') {
    session.type = 'auto'
    return
  }
  if (next === 'earpiece' || micCaptureActive) {
    session.type = 'play-and-record'
    return
  }
  session.type = 'playback'
}

export function setOutputRoute(next: OutputRoute) {
  route = next
  if (isHandheld()) applySession(next)
}

/** 开麦期间标记会话，避免 keepLoudspeaker 把 Android 麦切成 playback 静音上行。 */
export function setMicCaptureActive(on: boolean) {
  micCaptureActive = on
  if (isHandheld()) applySession(route)
}

/** 开麦会把系统音频模式打回听筒，手持设备上每次采集后都要把外放偏好再设回去。 */
export function keepLoudspeakerOnHandheld() {
  if (!isHandheld() || route !== 'loudspeaker') return
  applySession('loudspeaker')
}

export function releaseRemoteAudio(el: HTMLMediaElement) {
  if (!blocked.delete(el)) return
  emit()
}

/** 把一路远端声音挂上播放。自动播放被拦时记下来，等用户点一下再试。 */
export function armRemoteAudio(el: HTMLMediaElement) {
  el.autoplay = true
  el.setAttribute('playsinline', '')
  const vol = getSpeakerVolume() / 100
  if (Number.isFinite(vol)) el.volume = vol
  void el.play().then(() => {
    blocked.delete(el)
    emit()
  }).catch(() => {
    blocked.add(el)
    emit()
  })
}

/** 必须在用户点击的调用栈里执行，iOS 才放行。返回是否仍有被拦住的声音。 */
export async function resumeRemotePlayback(): Promise<boolean> {
  if (isHandheld()) applySession(route)
  const els = Array.from(document.querySelectorAll('audio'))
  for (const el of els) {
    if (!(el instanceof HTMLMediaElement)) continue
    if (!el.srcObject && !el.src) continue
    if (!el.paused && el.readyState > 0) {
      blocked.delete(el)
      continue
    }
    try {
      await el.play()
      blocked.delete(el)
    } catch {
      blocked.add(el)
    }
  }
  emit()
  return blocked.size > 0
}

let unlockInstalled = false

/** 页面上任意一次点击都再试着把被拦住的声音放出来，不要求用户找对那个按钮。 */
export function installPlaybackUnlock() {
  if (unlockInstalled || typeof window === 'undefined') return
  unlockInstalled = true
  const retry = () => { void resumeRemotePlayback() }
  window.addEventListener('pointerdown', retry, true)
  window.addEventListener('keydown', retry, true)
}
