/**
 * 基于公网 IP 解析地点，再用 Open-Meteo 取当前气温、风力风向与今日日出日落（均免费、免 key）。
 * 公网 IP 与上次成功结果不同时，忽略 1 小时缓存，重拉地点、天气和日出日落。
 * 失败时返回空串，调用方自行隐藏，不造假城市/天气。
 */

export type GeoWeather = {
  place: string
  weather: string
  sunrise: string
  sunset: string
  windDirection: string
  windScale: string
}

const EMPTY: GeoWeather = {
  place: '',
  weather: '',
  sunrise: '',
  sunset: '',
  windDirection: '',
  windScale: '',
}

const WMO: Record<number, string> = {
  0: '晴',
  1: '大部晴朗',
  2: '多云',
  3: '阴',
  45: '雾',
  48: '雾凇',
  51: '小毛毛雨',
  53: '毛毛雨',
  55: '大毛毛雨',
  61: '小雨',
  63: '中雨',
  65: '大雨',
  71: '小雪',
  73: '中雪',
  75: '大雪',
  80: '阵雨',
  81: '强阵雨',
  82: '暴雨',
  95: '雷阵雨',
  96: '雷阵雨伴冰雹',
  99: '强雷暴冰雹',
}

const WIND_DIRS = ['北风', '东北风', '东风', '东南风', '南风', '西南风', '西风', '西北风']

function windDirLabel(deg: unknown): string {
  const n = Number(deg)
  if (!Number.isFinite(n)) return ''
  const idx = Math.round((((n % 360) + 360) % 360) / 45) % 8
  return WIND_DIRS[idx] || ''
}

// Open-Meteo wind_speed_10m 默认单位为 km/h，按标准蒲福风力表换算级数。
function windScaleLabel(kmh: unknown): string {
  const v = Number(kmh)
  if (!Number.isFinite(v) || v < 0) return ''
  const thresholds = [1, 5, 11, 19, 28, 38, 49, 61, 74, 88, 102, 117]
  let level = 12
  for (let i = 0; i < thresholds.length; i++) {
    if (v <= thresholds[i]!) {
      level = i
      break
    }
  }
  return `${level}级`
}

function hhmmOf(iso: unknown): string {
  if (typeof iso !== 'string') return ''
  const m = iso.match(/T(\d{2}:\d{2})/)
  return m ? m[1]! : ''
}

function placeOf(city?: string, region?: string): string {
  const c = (city || '').trim()
  const r = (region || '').trim()
  if (c && r && c !== r) return `${r} · ${c}`
  return c || r || ''
}

const CACHE_KEY = 'wt.geoWeather.v1'
const CACHE_TTL_MS = 60 * 60 * 1000 // IP 未变时 1 小时内只刷新一次，避免频繁调用公网接口
const FAIL_COOLDOWN_KEY = 'wt.geoWeather.lastAttempt'
const ATTEMPT_IP_KEY = 'wt.geoWeather.lastAttemptIp'
let inflightPromise: Promise<GeoWeather> | null = null

type GeoCache = { ts: number; ip: string; data: GeoWeather }

function sameIp(a: string, b: string): boolean {
  return a.trim().toLowerCase() === b.trim().toLowerCase()
}

function ipText(value: unknown): string {
  return typeof value === 'string' ? value.trim() : ''
}

function isAbort(err: unknown): boolean {
  return err instanceof DOMException
    ? err.name === 'AbortError'
    : err instanceof Error && err.name === 'AbortError'
}

function readLastAttempt(): { ts: number; ip: string } {
  try {
    return {
      ts: Number(window.localStorage.getItem(FAIL_COOLDOWN_KEY) || '0') || 0,
      ip: window.localStorage.getItem(ATTEMPT_IP_KEY) || '',
    }
  } catch {
    return { ts: 0, ip: '' }
  }
}

function markAttemptNow(ip: string) {
  try {
    window.localStorage.setItem(FAIL_COOLDOWN_KEY, String(Date.now()))
    window.localStorage.setItem(ATTEMPT_IP_KEY, ip)
  } catch {
    /* ignore */
  }
}

/** IP 未变时沿用 1 小时冷却；换了 IP 则立刻允许再拉一次，同一个新 IP 失败后仍冷却。 */
function shouldCooldown(currentIp: string, ipChanged: boolean): boolean {
  const last = readLastAttempt()
  if (Date.now() - last.ts >= CACHE_TTL_MS) return false
  if (!ipChanged) return true
  return Boolean(currentIp && last.ip && sameIp(currentIp, last.ip))
}

function readCache(): GeoCache | null {
  try {
    const raw = window.localStorage.getItem(CACHE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as { ts?: number; ip?: unknown; data?: GeoWeather }
    if (!parsed?.data || typeof parsed.ts !== 'number') return null
    if (!parsed.data.place && !parsed.data.weather) return null
    return { ts: parsed.ts, ip: ipText(parsed.ip), data: parsed.data }
  } catch {
    return null
  }
}

function writeCache(data: GeoWeather, ip: string) {
  if (!data.place && !data.weather) return
  try {
    window.localStorage.setItem(
      CACHE_KEY,
      JSON.stringify({ ts: Date.now(), ip, data }),
    )
  } catch {
    /* ignore storage errors */
  }
}

/** 只取公网 IP，不消耗地理编码额度。探测失败返回空串，调用方按「未能确认是否变化」处理。 */
async function detectPublicIp(signal?: AbortSignal): Promise<string> {
  const sources = [
    'https://api.ipify.org?format=json',
    'https://get.geojs.io/v1/ip.json',
  ]
  for (const url of sources) {
    if (signal?.aborted) throw new DOMException('Aborted', 'AbortError')
    try {
      const data = await fetch(url, { signal }).then((r) => r.json())
      const ip = ipText(data?.ip)
      if (ip) return ip
    } catch (err) {
      if (signal?.aborted || isAbort(err)) {
        throw err instanceof Error ? err : new DOMException('Aborted', 'AbortError')
      }
    }
  }
  return ''
}

export async function fetchGeoWeather(signal?: AbortSignal): Promise<GeoWeather> {
  const cached = readCache()
  let currentIp = ''
  try {
    currentIp = await detectPublicIp(signal)
  } catch (err) {
    if (signal?.aborted || isAbort(err)) return cached?.data ?? { ...EMPTY }
    currentIp = ''
  }

  // 只和上次成功写入的 IP 比。缓存里还没有 IP 时另记一笔，补拉一次把 IP 和地点绑在一起。
  const ipChanged = Boolean(currentIp && cached?.ip && !sameIp(currentIp, cached.ip))
  const needIpBinding = Boolean(currentIp && cached && !cached.ip)
  const cacheFresh = Boolean(cached && Date.now() - cached.ts < CACHE_TTL_MS)
  if (!ipChanged && !needIpBinding && cacheFresh && cached) {
    return cached.data
  }
  if (inflightPromise) return inflightPromise
  // IP 变了必须重拉地点、天气、日出日落；IP 未变时 1 小时内不重复打地理与预报接口
  if (shouldCooldown(currentIp, ipChanged || needIpBinding)) {
    if (ipChanged) return { ...EMPTY }
    return cached ? cached.data : { ...EMPTY }
  }

  markAttemptNow(currentIp)
  inflightPromise = (async () => {
    const stale = () => (ipChanged ? { ...EMPTY } : cached ? cached.data : { ...EMPTY })
    // ipapi.co → ipwho.is → geojs.io 三级兜底，避免频繁刷新触发单源限流
    let lat = 0
    let lon = 0
    let place = ''
    let geoIp = currentIp
    const takeGeo = (geo: {
      ip?: unknown
      city?: string
      region?: string
      latitude?: unknown
      longitude?: unknown
    }) => {
      lat = Number(geo.latitude) || lat
      lon = Number(geo.longitude) || lon
      place = place || placeOf(geo.city, geo.region)
      geoIp = currentIp || ipText(geo.ip) || geoIp
    }
    try {
      const geo = await fetch('https://ipapi.co/json/', { signal }).then((r) => r.json())
      if (geo && !geo.error) takeGeo(geo)
    } catch (err) {
      if (signal?.aborted || isAbort(err)) return stale()
    }
    if (!place || !lat || !lon) {
      try {
        const geo = await fetch('https://ipwho.is/', { signal }).then((r) => r.json())
        if (geo?.success !== false) takeGeo(geo)
      } catch (err) {
        if (signal?.aborted || isAbort(err)) return stale()
      }
    }
    if (!place || !lat || !lon) {
      try {
        const geo = await fetch('https://get.geojs.io/v1/ip/geo.json', { signal }).then((r) => r.json())
        if (geo) takeGeo(geo)
      } catch (err) {
        if (signal?.aborted || isAbort(err)) return stale()
        return stale()
      }
    }
    if (!lat || !lon) return { ...stale(), place: place || stale().place }

    try {
      const url =
        `https://api.open-meteo.com/v1/forecast?latitude=${lat}&longitude=${lon}` +
        `&current=temperature_2m,weather_code,wind_speed_10m,wind_direction_10m` +
        `&daily=sunrise,sunset&forecast_days=1&timezone=auto`
      const wx = await fetch(url, { signal }).then((r) => r.json())
      const cur = wx?.current
      if (!cur) return { ...stale(), place: place || stale().place }
      const code = Number(cur.weather_code)
      const temp = cur.temperature_2m
      const label = WMO[code] || '天气'
      const t = typeof temp === 'number' ? `${Math.round(temp)}°C` : ''
      const sunrise = hhmmOf(wx?.daily?.sunrise?.[0])
      const sunset = hhmmOf(wx?.daily?.sunset?.[0])
      const windDirection = windDirLabel(cur.wind_direction_10m)
      const windScale = windScaleLabel(cur.wind_speed_10m)
      const result: GeoWeather = {
        place,
        weather: [label, t].filter(Boolean).join(' '),
        sunrise,
        sunset,
        windDirection,
        windScale,
      }
      writeCache(result, geoIp)
      return result
    } catch (err) {
      if (signal?.aborted || isAbort(err)) return stale()
      return { ...stale(), place: place || stale().place }
    }
  })().finally(() => {
    inflightPromise = null
  })

  return inflightPromise
}
