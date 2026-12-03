import { ref } from 'vue'

export type WatermarkLayout = 'br' | 'center' | 'tile' | 'diagonal'

export interface WatermarkPrefs {
  enabled: boolean
  text: string
  layout: WatermarkLayout
}

const KEY = 'wt.meetingWatermark.v1'

const DEFAULTS: WatermarkPrefs = {
  enabled: false,
  text: '',
  layout: 'diagonal',
}

function load(): WatermarkPrefs {
  try {
    const raw = localStorage.getItem(KEY)
    if (!raw) return { ...DEFAULTS }
    const parsed = JSON.parse(raw) as Partial<WatermarkPrefs>
    const layout = parsed.layout
    const ok = layout === 'br' || layout === 'center' || layout === 'tile' || layout === 'diagonal'
    return {
      enabled: !!parsed.enabled,
      text: typeof parsed.text === 'string' ? parsed.text.slice(0, 40) : '',
      layout: ok ? layout : 'diagonal',
    }
  } catch {
    return { ...DEFAULTS }
  }
}

const prefs = ref<WatermarkPrefs>(load())

export function useMeetingWatermark() {
  function save(next: WatermarkPrefs) {
    const stored: WatermarkPrefs = {
      enabled: !!next.enabled,
      text: next.text.trim().slice(0, 40),
      layout: next.layout,
    }
    prefs.value = stored
    localStorage.setItem(KEY, JSON.stringify(stored))
  }
  return { prefs, save }
}
