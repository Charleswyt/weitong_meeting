import { computed, onBeforeUnmount, onMounted, ref, type ComputedRef, type Ref } from 'vue'

/**
 * 断点与布局档位。
 * 精细指针（笔记本、台式机）按窗口宽度：手机 ≤767 / 平板 768–1023 / 桌面 ≥1024。
 * 触屏手机含折叠屏不按「变宽就变桌面」：窄折、宽折、双折、三折都保持 App 底栏。
 */
export type ViewportTier = 'phone' | 'tablet' | 'desktop'
export type FoldSpan = 'none' | 'narrow' | 'wide' | 'triple'

export const VIEWPORT_PHONE_MAX = 767
export const VIEWPORT_TABLET_MAX = 1023

/** 桌面浏览器缩放夹在这个区间，避免缩到不可用。手持设备不改系统缩放。 */
const DESKTOP_ZOOM_MIN = 0.8
const DESKTOP_ZOOM_MAX = 1.5

function readTier(w: number): ViewportTier {
  if (w <= VIEWPORT_PHONE_MAX) return 'phone'
  if (w <= VIEWPORT_TABLET_MAX) return 'tablet'
  return 'desktop'
}

function isCoarsePointer(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false
  return window.matchMedia('(hover: none) and (pointer: coarse)').matches
}

function segmentCount(): number {
  const vv = window.visualViewport as (VisualViewport & { segments?: unknown[] }) | null
  const n = vv?.segments?.length || 0
  return n > 1 ? n : 1
}

function classify(w: number, h: number): { tier: ViewportTier; fold: FoldSpan; appShell: boolean } {
  const coarse = isCoarsePointer()
  const segments = segmentCount()
  const shortSide = Math.min(w, h)
  const longSide = Math.max(w, h)
  const phoneShaped = longSide / Math.max(shortSide, 1) >= 1.55

  // 折叠屏跨屏，或又高又窄的手机形态（含展开后的内屏）。平板更接近正方形，不进这里。
  if (coarse && (segments >= 2 || phoneShaped)) {
    let fold: FoldSpan = 'narrow'
    if (segments >= 3 || (w >= 1100 && phoneShaped)) fold = 'triple'
    else if (segments === 2 || w >= 600) fold = 'wide'
    return { tier: fold === 'narrow' ? 'phone' : 'tablet', fold, appShell: true }
  }
  if (coarse) return { tier: 'tablet', fold: 'none', appShell: false }

  const tier = readTier(w)
  return { tier, fold: 'none', appShell: tier === 'phone' }
}

function clampDesktopZoom() {
  const root = document.documentElement
  if (isCoarsePointer()) {
    if (root.style.zoom) root.style.zoom = ''
    return
  }
  const scale = window.visualViewport?.scale || 1
  if (scale < DESKTOP_ZOOM_MIN || scale > DESKTOP_ZOOM_MAX) {
    const target = Math.min(DESKTOP_ZOOM_MAX, Math.max(DESKTOP_ZOOM_MIN, scale))
    root.style.zoom = String(target / scale)
  } else if (root.style.zoom) {
    root.style.zoom = ''
  }
}

export interface ViewportApi {
  width: Ref<number>
  height: Ref<number>
  tier: Ref<ViewportTier>
  fold: Ref<FoldSpan>
  isPhone: ComputedRef<boolean>
  isTablet: ComputedRef<boolean>
  isDesktop: ComputedRef<boolean>
  /** 手机或平板，以及展开后的折叠屏：会中控制收进「更多」。 */
  isCompact: ComputedRef<boolean>
  /** 底栏 + 抽屉，而不是桌面侧栏。折叠屏展开后仍走这一套。 */
  isAppShell: ComputedRef<boolean>
}

/**
 * 视口档位。会中页用它决定「主控键 vs 更多」、布局强制宫格；
 * 外壳用它决定侧栏抽屉 / 底栏。
 */
export function useViewport(): ViewportApi {
  const initial = typeof window !== 'undefined'
    ? classify(window.innerWidth, window.innerHeight)
    : { tier: 'desktop' as ViewportTier, fold: 'none' as FoldSpan, appShell: false }
  const width = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)
  const height = ref(typeof window !== 'undefined' ? window.innerHeight : 800)
  const tier = ref<ViewportTier>(initial.tier)
  const fold = ref<FoldSpan>(initial.fold)
  const appShell = ref(initial.appShell)

  let viewportTimer: ReturnType<typeof setTimeout> | null = null

  function sync(fromVisualViewport = false) {
    width.value = window.innerWidth
    height.value = window.innerHeight
    // 地址栏伸缩只改 visualViewport 高度；形态判定改用 screen，避免窄屏反复翻转 phone/tablet。
    const formW = window.screen?.width || width.value
    const formH = window.screen?.height || height.value
    const next = fromVisualViewport
      ? classify(width.value, Math.max(height.value, formH * 0.6))
      : classify(
          width.value,
          isCoarsePointer() ? Math.max(height.value, formH * 0.55) : height.value,
        )
    // 宽度未跨断点时，勿因高度抖动改 tier（会触发会中强制宫格 + 播放器重建闪烁）
    const widthTier = readTier(width.value)
    if (fromVisualViewport && !isCoarsePointer() && widthTier === tier.value) {
      clampDesktopZoom()
      return
    }
    if (
      next.tier === tier.value &&
      next.fold === fold.value &&
      next.appShell === appShell.value
    ) {
      clampDesktopZoom()
      return
    }
    tier.value = next.tier
    fold.value = next.fold
    appShell.value = next.appShell
    const root = document.documentElement
    root.dataset.vp = next.tier
    root.dataset.fold = next.fold
    root.dataset.app = next.appShell ? '1' : '0'
    clampDesktopZoom()
  }

  function onWindowResize() {
    if (viewportTimer) clearTimeout(viewportTimer)
    viewportTimer = setTimeout(() => {
      viewportTimer = null
      sync(false)
    }, 80)
  }

  function onVisualViewportResize() {
    if (viewportTimer) clearTimeout(viewportTimer)
    viewportTimer = setTimeout(() => {
      viewportTimer = null
      sync(true)
    }, 120)
  }

  onMounted(() => {
    sync(false)
    window.addEventListener('resize', onWindowResize, { passive: true })
    window.visualViewport?.addEventListener('resize', onVisualViewportResize)
    window.screen?.orientation?.addEventListener?.('change', onWindowResize)
  })
  onBeforeUnmount(() => {
    if (viewportTimer) clearTimeout(viewportTimer)
    window.removeEventListener('resize', onWindowResize)
    window.visualViewport?.removeEventListener('resize', onVisualViewportResize)
    window.screen?.orientation?.removeEventListener?.('change', onWindowResize)
  })

  return {
    width,
    height,
    tier,
    fold,
    isPhone: computed(() => tier.value === 'phone'),
    isTablet: computed(() => tier.value === 'tablet'),
    isDesktop: computed(() => tier.value === 'desktop'),
    isCompact: computed(() => tier.value !== 'desktop'),
    isAppShell: computed(() => appShell.value),
  }
}
