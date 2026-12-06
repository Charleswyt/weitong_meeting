export type DeviceFxTier = 'full' | 'lite' | 'off'

/** 与 playbackOutput.isHandheld 同判据，本地一份以免 clientPrefs↔audioRouting 循环依赖。 */
function isHandheldLocal(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false
  return window.matchMedia('(hover: none) and (pointer: coarse)').matches
}

/**
 * 低端机判定：手持设备，或硬件并发 / 设备内存明显偏弱。
 * 用于默认关闭虚化与画质增强，降低会中 CPU/GPU 压力。
 *
 * 注意：本文件不得 import clientPrefs / audioRouting / playbackOutput，
 * 否则会在 clientPrefs 初始化阶段形成环（实测：listeners before initialization → 卡在启动页）。
 */
export function isLowEndDevice(): boolean {
  if (typeof navigator === 'undefined') return false
  if (isHandheldLocal()) return true
  const cores = Number(navigator.hardwareConcurrency || 0)
  const mem = Number((navigator as Navigator & { deviceMemory?: number }).deviceMemory || 0)
  if (cores > 0 && cores <= 4) return true
  if (mem > 0 && mem <= 4) return true
  return false
}

/** full=允许特效；lite=仅允许轻量；off=强制关闭 GPU 特效 */
export function deviceFxTier(): DeviceFxTier {
  if (isLowEndDevice()) return 'off'
  return 'full'
}

export function shouldSkipGpuFx(): boolean {
  return deviceFxTier() !== 'full'
}
