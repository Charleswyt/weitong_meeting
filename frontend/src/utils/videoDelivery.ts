import type { components } from '@/types/api.gen'
import { clientPrefs, updateClientPrefs } from '@/utils/clientPrefs'

export type VideoDelivery = components['schemas']['VideoDelivery']
export type VideoKind = 'camera' | 'screen'
/** UI 传输方式：adaptive 仅本端偏好，上报/发布时会解析成 original 或 cloud。 */
export type UiTransportMode = 'original' | 'cloud' | 'adaptive'
export type UiVideoDelivery = Omit<VideoDelivery, 'transportMode'> & {
  transportMode: UiTransportMode
}

export const strategies = [
  { value: 'source_frames', label: '原始帧率' },
  { value: 'bandwidth_first', label: '动态帧率' },
  { value: 'optimized', label: '优化策略' },
] as const

const ADAPTIVE_KEY = 'weitong.delivery.adaptive'
const ADAPTIVE_EFFECTIVE_KEY = 'weitong.delivery.adaptive.effective'

function adaptiveFlag(kind: VideoKind): boolean {
  try {
    return localStorage.getItem(`${ADAPTIVE_KEY}.${kind}`) === '1'
  } catch {
    return false
  }
}

function setAdaptiveFlag(kind: VideoKind, on: boolean) {
  try {
    localStorage.setItem(`${ADAPTIVE_KEY}.${kind}`, on ? '1' : '0')
  } catch {
    /* private mode */
  }
}

/** 自适应当前落到的实际模式（供发布与切换用）。 */
export function readAdaptiveEffective(kind: VideoKind): 'original' | 'cloud' {
  try {
    const v = localStorage.getItem(`${ADAPTIVE_EFFECTIVE_KEY}.${kind}`)
    return v === 'cloud' ? 'cloud' : 'original'
  } catch {
    return 'original'
  }
}

export function writeAdaptiveEffective(kind: VideoKind, mode: 'original' | 'cloud') {
  try {
    localStorage.setItem(`${ADAPTIVE_EFFECTIVE_KEY}.${kind}`, mode)
  } catch {
    /* ignore */
  }
}

export function isAdaptiveDelivery(kind: VideoKind): boolean {
  return adaptiveFlag(kind)
}

// 账号维度的传输偏好存在后端 user_client_pref；account 参数保留只为兼容旧调用点。
export function readDelivery(_account: string, kind: VideoKind): UiVideoDelivery {
  const value = kind === 'camera' ? clientPrefs.cameraDelivery : clientPrefs.screenDelivery
  const base = { ...value } as VideoDelivery
  if (adaptiveFlag(kind)) {
    return { ...base, transportMode: 'adaptive' }
  }
  return {
    ...base,
    transportMode: base.transportMode === 'cloud' ? 'cloud' : 'original',
  }
}

/** 发布/会中切换用的真实 delivery（不含 adaptive）。 */
export function resolveDeliveryForPublish(
  account: string,
  kind: VideoKind,
): VideoDelivery {
  const ui = readDelivery(account, kind)
  if (ui.transportMode !== 'adaptive') {
    return {
      transportMode: ui.transportMode,
      encodingStrategy: ui.encodingStrategy,
      targetBitrateKbps: ui.targetBitrateKbps,
    }
  }
  return {
    transportMode: readAdaptiveEffective(kind),
    encodingStrategy: ui.encodingStrategy || 'bandwidth_first',
    targetBitrateKbps: ui.targetBitrateKbps,
  }
}

/**
 * 根据链路质量给出自适应目标。带滞后：一般(fair)保持现状，只在 good/poor 明确切换。
 */
export function pickAdaptiveMode(
  level: 'good' | 'fair' | 'poor' | '',
  current: 'original' | 'cloud',
): 'original' | 'cloud' {
  if (level === 'good') return 'original'
  if (level === 'poor') return 'cloud'
  return current
}

export function saveDelivery(_account: string, kind: VideoKind, value: UiVideoDelivery) {
  const adaptive = value.transportMode === 'adaptive'
  setAdaptiveFlag(kind, adaptive)
  const transportMode: 'original' | 'cloud' = adaptive
    ? readAdaptiveEffective(kind)
    : value.transportMode === 'cloud'
      ? 'cloud'
      : 'original'
  if (!adaptive) writeAdaptiveEffective(kind, transportMode)
  const pref = {
    transportMode,
    encodingStrategy: value.encodingStrategy,
    targetBitrateKbps: value.targetBitrateKbps,
  } as typeof clientPrefs.cameraDelivery
  return updateClientPrefs(
    kind === 'camera' ? { cameraDelivery: pref } : { screenDelivery: pref },
    { immediate: true },
  )
}
