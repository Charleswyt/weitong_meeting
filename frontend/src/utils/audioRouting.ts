/**
 * 本机音频输出 / 麦克风自动路由工具：
 * 解决插入 HDMI/DP 显示器后系统默认切到无喇叭显示口导致会议无声，
 * 或拔插音频设备后麦克风/扬声器失效的问题。
 */
import { clientPrefs, onClientPrefsChange, updateClientPrefs } from '@/utils/clientPrefs'

const DISPLAY_AUDIO_RE =
  /\b(hdmi|displayport|dp\b|nvidia\s+high\s+definition|amd\s+high\s+definition|intel\(r\)\s+display|digital\s+audio\s*\(hdmi\)|monitor\s+audio)/i

const BUILTIN_SPEAKER_RE =
  /(扬声器|耳机|speaker|headphone|headset|realtek|built-?in|internal|macbook|conexant|synaptics|alc\d+)/i

const VIRTUAL_MIC_RE =
  /(立体声混音|stereo\s+mix|virtual|vb-?cable|voicemeeter|obs\b|hdmi|displayport)/i

/** 有线耳机、蓝牙耳机、头戴通话设备。显示口上的 HDMI 音频不算。 */
const HEADSET_RE =
  /(headphone|headset|earbud|airpods?|buds|bluetooth|蓝牙|耳机|hands-?free|a2dp|hfp|freebuds|jabra|plantronics)/i

export function isDisplayAudioDevice(label: string): boolean {
  return DISPLAY_AUDIO_RE.test(label || '')
}

export function isVirtualOrInvalidMic(label: string): boolean {
  return VIRTUAL_MIC_RE.test(label || '')
}

export function isHeadsetLabel(label: string): boolean {
  const text = label || ''
  if (!text || isDisplayAudioDevice(text)) return false
  return HEADSET_RE.test(text)
}

export interface HeadsetRoute {
  speakerId: string
  speakerLabel: string
  micId: string
  micLabel: string
}

function headsetRank(label: string): number {
  const text = label.toLowerCase()
  if (/headset|hands-?free|hfp|通话/.test(text)) return 3
  if (isHeadsetLabel(label)) return 2
  return 0
}

/** 当前枚举里是否有耳机。扬声器优先通话用的 Headset，而不是只放音乐的 A2DP。 */
export function findHeadset(devices: MediaDeviceInfo[]): HeadsetRoute | null {
  const outputs = devices.filter((d) => d.kind === 'audiooutput' && d.deviceId && d.deviceId !== 'communications')
  const inputs = devices.filter((d) => d.kind === 'audioinput' && d.deviceId && d.deviceId !== 'communications')
  const speakers = outputs
    .filter((d) => d.deviceId !== 'default' && isHeadsetLabel(d.label))
    .sort((a, b) => headsetRank(b.label) - headsetRank(a.label))
  const mics = inputs.filter((d) => d.deviceId !== 'default' && isHeadsetLabel(d.label) && !isVirtualOrInvalidMic(d.label))
  const speaker = speakers[0]
  const mic = mics[0]
  const fallback = outputs.find((d) => d.deviceId === 'default' && isHeadsetLabel(d.label))
  if (!speaker && !mic && !fallback) return null
  return {
    speakerId: speaker?.deviceId || fallback?.deviceId || '',
    speakerLabel: speaker?.label || mic?.label || fallback?.label || '耳机',
    micId: mic?.deviceId || '',
    micLabel: mic?.label || '',
  }
}

export function headsetDeviceIds(devices: MediaDeviceInfo[]): Set<string> {
  const ids = new Set<string>()
  for (const d of devices) {
    if ((d.kind === 'audioinput' || d.kind === 'audiooutput') && isHeadsetLabel(d.label) && d.deviceId) {
      ids.add(`${d.kind}:${d.deviceId}`)
    }
  }
  return ids
}

/** 耳机还在时，挑一颗不是耳机的麦克风，供切回外放。 */
export function pickBuiltinMicId(devices: MediaDeviceInfo[]): string {
  const inputs = devices.filter((d) => d.kind === 'audioinput' && d.deviceId && d.deviceId !== 'default' && d.deviceId !== 'communications')
  const builtin = inputs.find((d) => !isHeadsetLabel(d.label) && !isVirtualOrInvalidMic(d.label))
  return builtin?.deviceId || ''
}

/**
 * 选出本机实际生效的扬声器 deviceId：
 * 1. 若用户手动选定了一个仍在列表里的设备，尊重它（包括 HDMI 显示器喇叭）；
 * 2. 否则优先挑选本机自带扬声器/耳机（避开 HDMI / DisplayPort 无喇叭口）；
 * 3. 若全都是 HDMI 或无标签，退回 default。
 */
export function pickPreferredSpeakerId(
  devices: MediaDeviceInfo[],
  preferredId?: string,
): { deviceId: string; label: string; avoidedHdmi: boolean } {
  const outputs = devices.filter((d) => d.kind === 'audiooutput' && d.deviceId)
  if (!outputs.length) return { deviceId: '', label: '', avoidedHdmi: false }

  const defaultDev = outputs.find((d) => d.deviceId === 'default')
  const defaultLooksHdmi = !!defaultDev && isDisplayAudioDevice(defaultDev.label)

  if (preferredId && preferredId !== 'default') {
    const matched = outputs.find((d) => d.deviceId === preferredId)
    // 用户点名的设备就是要用的那一只：HDMI 显示器喇叭也一样，不能悄悄换成别的。
    if (matched) {
      return { deviceId: matched.deviceId, label: matched.label, avoidedHdmi: false }
    }
  }

  const concrete = outputs.filter((d) => d.deviceId !== 'default' && d.deviceId !== 'communications')
  const builtin = concrete.find((d) => BUILTIN_SPEAKER_RE.test(d.label) && !isDisplayAudioDevice(d.label))
  if (builtin) {
    return { deviceId: builtin.deviceId, label: builtin.label, avoidedHdmi: defaultLooksHdmi }
  }

  const nonHdmi = concrete.find((d) => !isDisplayAudioDevice(d.label))
  if (nonHdmi) {
    return { deviceId: nonHdmi.deviceId, label: nonHdmi.label, avoidedHdmi: defaultLooksHdmi }
  }

  return { deviceId: defaultDev?.deviceId || outputs[0].deviceId, label: defaultDev?.label || outputs[0].label, avoidedHdmi: false }
}

/**
 * 选出本机实际生效的麦克风 deviceId：
 * 1. 若用户手动指定的麦克风仍在列表，保留（包括虚拟声卡）；
 * 2. 否则优先挑选本机真实麦克风（排除立体声混音/虚拟声卡/HDMI）。
 */
export function pickPreferredMicId(
  devices: MediaDeviceInfo[],
  preferredId?: string,
): { deviceId: string; label: string } {
  const inputs = devices.filter((d) => d.kind === 'audioinput' && d.deviceId)
  if (!inputs.length) return { deviceId: '', label: '' }

  if (preferredId && preferredId !== 'default') {
    const matched = inputs.find((d) => d.deviceId === preferredId)
    // 点名的麦克风（含虚拟声卡/立体声混音）照用，只在没点名时才自动避开虚拟口。
    if (matched) {
      return { deviceId: matched.deviceId, label: matched.label }
    }
  }

  const concrete = inputs.filter((d) => d.deviceId !== 'default' && d.deviceId !== 'communications')
  const realMic = concrete.find((d) => !isVirtualOrInvalidMic(d.label))
  if (realMic) return { deviceId: realMic.deviceId, label: realMic.label }

  return { deviceId: inputs[0].deviceId, label: inputs[0].label }
}

type SinkMediaElement = HTMLMediaElement & { setSinkId?: (id: string) => Promise<void> }

export async function applySinkIdToElement(el: HTMLMediaElement, sinkId: string): Promise<void> {
  const sinkEl = el as SinkMediaElement
  if (typeof sinkEl.setSinkId !== 'function' || sinkEl.sinkId === sinkId) return
  try {
    await sinkEl.setSinkId(sinkId)
  } catch {
    // 浏览器不支持或权限未放行时静默降级到系统默认
  }
}

export function getSpeakerVolume(): number {
  const n = Number(clientPrefs.speakerVolume)
  if (!Number.isFinite(n)) return 80
  return Math.min(100, Math.max(0, Math.round(n)))
}

function applySpeakerVolume(clamped: number) {
  for (const el of Array.from(document.querySelectorAll('audio'))) {
    el.volume = clamped / 100
  }
}

export function setSpeakerVolume(vol: number): number {
  const clamped = Math.min(100, Math.max(0, Math.round(vol)))
  void updateClientPrefs({ speakerVolume: clamped })
  applySpeakerVolume(clamped)
  return clamped
}

onClientPrefsChange((p) => {
  if (typeof document !== 'undefined') applySpeakerVolume(p.speakerVolume)
})

export async function syncAllRemoteAudioElements(
  muted: boolean,
  sinkId: string,
  hear?: (ownerId: string) => boolean,
): Promise<void> {
  const els = Array.from(document.querySelectorAll('audio'))
  const vol = getSpeakerVolume() / 100
  for (const el of els) {
    const owner = el.dataset.ownerId || ''
    el.muted = muted || (!!hear && !!owner && !hear(owner))
    el.volume = vol
    await applySinkIdToElement(el, sinkId)
  }
}
