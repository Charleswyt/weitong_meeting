/** 设置页「时间设置」：IANA 时区城市与显示偏好（先 localStorage，预留登录后同步）。 */

export type TimeDisplayPrefs = {
  hour24: boolean
  showSeconds: boolean
  showDate: boolean
  showOffset: boolean
  showRelative: boolean
}

export type TimeCity = {
  id: string
  name: string
  nameEn: string
  timeZone: string
  /** 全拼，如 beijing / xinjiapo */
  pinyin?: string
  /** 拼音首字母，如 bj */
  py?: string
  country?: string
  countryEn?: string
  /** 额外别名：国家简称、旧称、常见拼写 */
  aliases?: string[]
  lon?: number
  lat?: number
  pinned?: boolean
}

export type TimeSettingsState = {
  customCities: TimeCity[]
  prefs: TimeDisplayPrefs
  /** 当前高亮城市（地图 ↔ 卡片联动） */
  selectedId: string
}

export const LOCAL_CITY_ID = 'beijing'
export const LOCAL_TIME_ZONE = 'Asia/Shanghai'

function city(
  partial: TimeCity & {
    pinyin: string
    py: string
    country: string
    countryEn: string
  },
): TimeCity {
  return partial
}

export const FEATURED_CITIES: TimeCity[] = [
  city({
    id: 'beijing',
    name: '北京',
    nameEn: 'Beijing',
    timeZone: 'Asia/Shanghai',
    pinyin: 'beijing',
    py: 'bj',
    country: '中国',
    countryEn: 'China',
    aliases: ['prc', 'cn', 'zhongguo'],
    lon: 116.4,
    lat: 39.9,
  }),
  city({
    id: 'london',
    name: '伦敦',
    nameEn: 'London',
    timeZone: 'Europe/London',
    pinyin: 'lundun',
    py: 'ld',
    country: '英国',
    countryEn: 'United Kingdom',
    aliases: ['uk', 'britain', 'england', 'yingguo'],
    lon: -0.12,
    lat: 51.5,
  }),
  city({
    id: 'washington',
    name: '华盛顿',
    nameEn: 'Washington',
    timeZone: 'America/New_York',
    pinyin: 'huashengdun',
    py: 'hsd',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'america', 'dc', 'meiguo'],
    lon: -77.04,
    lat: 38.91,
  }),
  city({
    id: 'paris',
    name: '巴黎',
    nameEn: 'Paris',
    timeZone: 'Europe/Paris',
    pinyin: 'bali',
    py: 'bl',
    country: '法国',
    countryEn: 'France',
    aliases: ['faguo'],
    lon: 2.35,
    lat: 48.86,
  }),
  city({
    id: 'moscow',
    name: '莫斯科',
    nameEn: 'Moscow',
    timeZone: 'Europe/Moscow',
    pinyin: 'mosike',
    py: 'msk',
    country: '俄罗斯',
    countryEn: 'Russia',
    aliases: ['ru', 'eluosi'],
    lon: 37.62,
    lat: 55.76,
  }),
]

/** 搜索目录：常用城市（中英文 / 拼音 / 国家 / IANA） */
export const CITY_CATALOG: TimeCity[] = [
  ...FEATURED_CITIES,
  city({
    id: 'shanghai',
    name: '上海',
    nameEn: 'Shanghai',
    timeZone: 'Asia/Shanghai',
    pinyin: 'shanghai',
    py: 'sh',
    country: '中国',
    countryEn: 'China',
    aliases: ['cn', 'zhongguo'],
    lon: 121.47,
    lat: 31.23,
  }),
  city({
    id: 'guangzhou',
    name: '广州',
    nameEn: 'Guangzhou',
    timeZone: 'Asia/Shanghai',
    pinyin: 'guangzhou',
    py: 'gz',
    country: '中国',
    countryEn: 'China',
    aliases: ['cn', 'zhongguo'],
    lon: 113.26,
    lat: 23.13,
  }),
  city({
    id: 'shenzhen',
    name: '深圳',
    nameEn: 'Shenzhen',
    timeZone: 'Asia/Shanghai',
    pinyin: 'shenzhen',
    py: 'sz',
    country: '中国',
    countryEn: 'China',
    aliases: ['cn', 'zhongguo'],
    lon: 114.06,
    lat: 22.54,
  }),
  city({
    id: 'tokyo',
    name: '东京',
    nameEn: 'Tokyo',
    timeZone: 'Asia/Tokyo',
    pinyin: 'dongjing',
    py: 'dj',
    country: '日本',
    countryEn: 'Japan',
    aliases: ['jp', 'riben'],
    lon: 139.69,
    lat: 35.68,
  }),
  city({
    id: 'osaka',
    name: '大阪',
    nameEn: 'Osaka',
    timeZone: 'Asia/Tokyo',
    pinyin: 'daban',
    py: 'db',
    country: '日本',
    countryEn: 'Japan',
    aliases: ['jp', 'riben'],
    lon: 135.5,
    lat: 34.69,
  }),
  city({
    id: 'seoul',
    name: '首尔',
    nameEn: 'Seoul',
    timeZone: 'Asia/Seoul',
    pinyin: 'shouer',
    py: 'se',
    country: '韩国',
    countryEn: 'South Korea',
    aliases: ['korea', 'kr', 'hanguo'],
    lon: 126.98,
    lat: 37.57,
  }),
  city({
    id: 'singapore',
    name: '新加坡',
    nameEn: 'Singapore',
    timeZone: 'Asia/Singapore',
    pinyin: 'xinjiapo',
    py: 'xjp',
    country: '新加坡',
    countryEn: 'Singapore',
    aliases: ['sg'],
    lon: 103.85,
    lat: 1.29,
  }),
  city({
    id: 'hongkong',
    name: '香港',
    nameEn: 'Hong Kong',
    timeZone: 'Asia/Hong_Kong',
    pinyin: 'xianggang',
    py: 'xg',
    country: '中国',
    countryEn: 'China',
    aliases: ['hk', 'hongkong', 'cn', 'zhongguo'],
    lon: 114.17,
    lat: 22.32,
  }),
  city({
    id: 'taipei',
    name: '台北',
    nameEn: 'Taipei',
    timeZone: 'Asia/Taipei',
    pinyin: 'taibei',
    py: 'tb',
    country: '中国',
    countryEn: 'China',
    aliases: ['taiwan', 'tw', 'cn', 'zhongguo'],
    lon: 121.57,
    lat: 25.04,
  }),
  city({
    id: 'sydney',
    name: '悉尼',
    nameEn: 'Sydney',
    timeZone: 'Australia/Sydney',
    pinyin: 'xini',
    py: 'xn',
    country: '澳大利亚',
    countryEn: 'Australia',
    aliases: ['au', 'aodaliya'],
    lon: 151.21,
    lat: -33.87,
  }),
  city({
    id: 'melbourne',
    name: '墨尔本',
    nameEn: 'Melbourne',
    timeZone: 'Australia/Melbourne',
    pinyin: 'moerben',
    py: 'meb',
    country: '澳大利亚',
    countryEn: 'Australia',
    aliases: ['au', 'aodaliya'],
    lon: 144.96,
    lat: -37.81,
  }),
  city({
    id: 'mumbai',
    name: '孟买',
    nameEn: 'Mumbai',
    timeZone: 'Asia/Kolkata',
    pinyin: 'mengmai',
    py: 'mm',
    country: '印度',
    countryEn: 'India',
    aliases: ['in', 'bombay', 'yindu'],
    lon: 72.88,
    lat: 19.08,
  }),
  city({
    id: 'new_delhi',
    name: '新德里',
    nameEn: 'New Delhi',
    timeZone: 'Asia/Kolkata',
    pinyin: 'xindeli',
    py: 'xdl',
    country: '印度',
    countryEn: 'India',
    aliases: ['in', 'delhi', 'yindu'],
    lon: 77.21,
    lat: 28.61,
  }),
  city({
    id: 'dubai',
    name: '迪拜',
    nameEn: 'Dubai',
    timeZone: 'Asia/Dubai',
    pinyin: 'dibai',
    py: 'db',
    country: '阿联酋',
    countryEn: 'United Arab Emirates',
    aliases: ['uae', 'alianqiu'],
    lon: 55.27,
    lat: 25.2,
  }),
  city({
    id: 'berlin',
    name: '柏林',
    nameEn: 'Berlin',
    timeZone: 'Europe/Berlin',
    pinyin: 'bolin',
    py: 'bl',
    country: '德国',
    countryEn: 'Germany',
    aliases: ['de', 'deguo'],
    lon: 13.41,
    lat: 52.52,
  }),
  city({
    id: 'frankfurt',
    name: '法兰克福',
    nameEn: 'Frankfurt',
    timeZone: 'Europe/Berlin',
    pinyin: 'falankefu',
    py: 'flkf',
    country: '德国',
    countryEn: 'Germany',
    aliases: ['de', 'deguo'],
    lon: 8.68,
    lat: 50.11,
  }),
  city({
    id: 'rome',
    name: '罗马',
    nameEn: 'Rome',
    timeZone: 'Europe/Rome',
    pinyin: 'luoma',
    py: 'lm',
    country: '意大利',
    countryEn: 'Italy',
    aliases: ['it', 'yidali'],
    lon: 12.5,
    lat: 41.9,
  }),
  city({
    id: 'milan',
    name: '米兰',
    nameEn: 'Milan',
    timeZone: 'Europe/Rome',
    pinyin: 'milan',
    py: 'ml',
    country: '意大利',
    countryEn: 'Italy',
    aliases: ['it', 'yidali'],
    lon: 9.19,
    lat: 45.46,
  }),
  city({
    id: 'madrid',
    name: '马德里',
    nameEn: 'Madrid',
    timeZone: 'Europe/Madrid',
    pinyin: 'madeli',
    py: 'mdl',
    country: '西班牙',
    countryEn: 'Spain',
    aliases: ['es', 'xibanya'],
    lon: -3.7,
    lat: 40.42,
  }),
  city({
    id: 'cairo',
    name: '开罗',
    nameEn: 'Cairo',
    timeZone: 'Africa/Cairo',
    pinyin: 'kailuo',
    py: 'kl',
    country: '埃及',
    countryEn: 'Egypt',
    aliases: ['eg', 'aiji'],
    lon: 31.24,
    lat: 30.04,
  }),
  city({
    id: 'lagos',
    name: '拉各斯',
    nameEn: 'Lagos',
    timeZone: 'Africa/Lagos',
    pinyin: 'lagesi',
    py: 'lgs',
    country: '尼日利亚',
    countryEn: 'Nigeria',
    aliases: ['ng', 'niriliya'],
    lon: 3.38,
    lat: 6.52,
  }),
  city({
    id: 'sao_paulo',
    name: '圣保罗',
    nameEn: 'Sao Paulo',
    timeZone: 'America/Sao_Paulo',
    pinyin: 'shengbaoluo',
    py: 'sbl',
    country: '巴西',
    countryEn: 'Brazil',
    aliases: ['br', 'baxi'],
    lon: -46.63,
    lat: -23.55,
  }),
  city({
    id: 'rio',
    name: '里约热内卢',
    nameEn: 'Rio de Janeiro',
    timeZone: 'America/Sao_Paulo',
    pinyin: 'liyuereneilu',
    py: 'lyrnl',
    country: '巴西',
    countryEn: 'Brazil',
    aliases: ['br', 'rio', 'baxi'],
    lon: -43.17,
    lat: -22.91,
  }),
  city({
    id: 'mexico',
    name: '墨西哥城',
    nameEn: 'Mexico City',
    timeZone: 'America/Mexico_City',
    pinyin: 'moxigecheng',
    py: 'mxgc',
    country: '墨西哥',
    countryEn: 'Mexico',
    aliases: ['mx', 'moxige'],
    lon: -99.13,
    lat: 19.43,
  }),
  city({
    id: 'new_york',
    name: '纽约',
    nameEn: 'New York',
    timeZone: 'America/New_York',
    pinyin: 'niuyue',
    py: 'ny',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'nyc', 'meiguo'],
    lon: -74.01,
    lat: 40.71,
  }),
  city({
    id: 'los_angeles',
    name: '洛杉矶',
    nameEn: 'Los Angeles',
    timeZone: 'America/Los_Angeles',
    pinyin: 'luoshanji',
    py: 'lsj',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'la', 'meiguo'],
    lon: -118.24,
    lat: 34.05,
  }),
  city({
    id: 'chicago',
    name: '芝加哥',
    nameEn: 'Chicago',
    timeZone: 'America/Chicago',
    pinyin: 'zhijiage',
    py: 'zjg',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'meiguo'],
    lon: -87.63,
    lat: 41.88,
  }),
  city({
    id: 'san_francisco',
    name: '旧金山',
    nameEn: 'San Francisco',
    timeZone: 'America/Los_Angeles',
    pinyin: 'jiujinshan',
    py: 'jjs',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'sf', 'meiguo'],
    lon: -122.42,
    lat: 37.77,
  }),
  city({
    id: 'seattle',
    name: '西雅图',
    nameEn: 'Seattle',
    timeZone: 'America/Los_Angeles',
    pinyin: 'xiyatu',
    py: 'xyt',
    country: '美国',
    countryEn: 'United States',
    aliases: ['usa', 'us', 'meiguo'],
    lon: -122.33,
    lat: 47.61,
  }),
  city({
    id: 'toronto',
    name: '多伦多',
    nameEn: 'Toronto',
    timeZone: 'America/Toronto',
    pinyin: 'duolunduo',
    py: 'dld',
    country: '加拿大',
    countryEn: 'Canada',
    aliases: ['ca', 'jianada'],
    lon: -79.38,
    lat: 43.65,
  }),
  city({
    id: 'vancouver',
    name: '温哥华',
    nameEn: 'Vancouver',
    timeZone: 'America/Vancouver',
    pinyin: 'wengehua',
    py: 'wgh',
    country: '加拿大',
    countryEn: 'Canada',
    aliases: ['ca', 'jianada'],
    lon: -123.12,
    lat: 49.28,
  }),
  city({
    id: 'auckland',
    name: '奥克兰',
    nameEn: 'Auckland',
    timeZone: 'Pacific/Auckland',
    pinyin: 'aokelan',
    py: 'akl',
    country: '新西兰',
    countryEn: 'New Zealand',
    aliases: ['nz', 'xinxilan'],
    lon: 174.76,
    lat: -36.85,
  }),
  city({
    id: 'manchester',
    name: '曼彻斯特',
    nameEn: 'Manchester',
    timeZone: 'Europe/London',
    pinyin: 'manchesite',
    py: 'mcst',
    country: '英国',
    countryEn: 'United Kingdom',
    aliases: ['uk', 'yingguo'],
    lon: -2.24,
    lat: 53.48,
  }),
  city({
    id: 'lyon',
    name: '里昂',
    nameEn: 'Lyon',
    timeZone: 'Europe/Paris',
    pinyin: 'liang',
    py: 'la',
    country: '法国',
    countryEn: 'France',
    aliases: ['faguo'],
    lon: 4.84,
    lat: 45.76,
  }),
  city({
    id: 'st_petersburg',
    name: '圣彼得堡',
    nameEn: 'Saint Petersburg',
    timeZone: 'Europe/Moscow',
    pinyin: 'shengbidebao',
    py: 'sbdb',
    country: '俄罗斯',
    countryEn: 'Russia',
    aliases: ['ru', 'eluosi'],
    lon: 30.34,
    lat: 59.93,
  }),
]

export const DEFAULT_PREFS: TimeDisplayPrefs = {
  hour24: true,
  showSeconds: true,
  showDate: true,
  showOffset: true,
  showRelative: true,
}

const STORAGE_KEY = 'weitong.timeSettings.v1'

export function defaultTimeSettings(): TimeSettingsState {
  return {
    customCities: [],
    prefs: { ...DEFAULT_PREFS },
    selectedId: LOCAL_CITY_ID,
  }
}

function sanitizeCity(raw: unknown): TimeCity | null {
  if (!raw || typeof raw !== 'object') return null
  const o = raw as Record<string, unknown>
  const timeZone = String(o.timeZone || '').trim()
  const name = String(o.name || '').trim()
  if (!timeZone || !name) return null
  try {
    Intl.DateTimeFormat(undefined, { timeZone }).format(new Date())
  } catch {
    return null
  }
  return {
    id: String(o.id || `${timeZone}-${name}`),
    name,
    nameEn: String(o.nameEn || name),
    timeZone,
    lon: typeof o.lon === 'number' ? o.lon : undefined,
    lat: typeof o.lat === 'number' ? o.lat : undefined,
    pinned: !!o.pinned,
  }
}

export function loadTimeSettings(): TimeSettingsState {
  const base = defaultTimeSettings()
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return base
    const parsed = JSON.parse(raw) as Partial<TimeSettingsState>
    const cities = Array.isArray(parsed.customCities)
      ? parsed.customCities.map(sanitizeCity).filter((c): c is TimeCity => !!c)
      : []
    // 禁止同一 IANA 重复
    const seen = new Set<string>()
    const customCities: TimeCity[] = []
    for (const c of cities) {
      if (seen.has(c.timeZone)) continue
      seen.add(c.timeZone)
      customCities.push(c)
    }
    const prefs = { ...DEFAULT_PREFS, ...(parsed.prefs || {}) }
    const selectedId =
      typeof parsed.selectedId === 'string' && parsed.selectedId
        ? parsed.selectedId
        : LOCAL_CITY_ID
    return { customCities, prefs, selectedId }
  } catch {
    return base
  }
}

export function saveTimeSettings(state: TimeSettingsState): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state))
  } catch {
    /* private mode */
  }
  // 预留：已登录时同步到后端 user_client_pref
}

function norm(s: string): string {
  return s
    .normalize('NFKD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9\u4e00-\u9fff]+/g, '')
}

/** 子序列模糊：bjn ⊆ beijing；要求首字母一致，避免 sha ⊆ jiujinshan */
function fuzzySubseq(query: string, text: string): boolean {
  if (query.length < 3 || !text || text[0] !== query[0]) return false
  let i = 0
  for (const ch of text) {
    if (ch === query[i]) i += 1
    if (i >= query.length) return true
  }
  return false
}

function matchField(q: string, field: string, allowFuzzy: boolean): number {
  if (!field) return 0
  if (field === q) return 100
  if (field.startsWith(q)) return 80
  // 短词不做 includes，避免 au ⊆ saopaulo、us ⊆ australia
  if (q.length >= 3 && field.includes(q)) return 60
  if (allowFuzzy && fuzzySubseq(q, field)) return 40
  return 0
}

/** 国家 / 别名（精确与前缀，不做子序列模糊） */
function countryFields(c: TimeCity): string[] {
  return [c.country || '', c.countryEn || '', ...(c.aliases || [])]
    .filter(Boolean)
    .map(norm)
}

function scoreCity(queryRaw: string, c: TimeCity): number {
  const q = norm(queryRaw)
  if (!q) return 0
  let best = 0
  // 中英文名：前缀 / 包含 / 模糊
  for (const f of [c.name, c.nameEn].map(norm)) {
    best = Math.max(best, matchField(q, f, true))
  }
  // 全拼：精确与前缀（模糊留给英文名，避免 sha 误伤其它 sh 开头城市）
  for (const f of [c.pinyin || ''].map(norm)) {
    if (!f) continue
    if (f === q) best = Math.max(best, 100)
    else if (f.startsWith(q)) best = Math.max(best, 80)
  }
  // 拼音首字母、IANA：精确 / 前缀
  for (const f of [c.py || ''].map(norm)) {
    best = Math.max(best, matchField(q, f, false))
  }
  const zone = c.timeZone.toLowerCase()
  for (const f of [zone, zone.replace(/[_/]/g, ''), zone.replace(/[_/]/g, ' ')].map(
    norm,
  )) {
    best = Math.max(best, matchField(q, f, false))
  }
  for (const f of countryFields(c)) {
    if (f === q) best = Math.max(best, 90)
    else if (q.length >= 2 && f.startsWith(q)) best = Math.max(best, 72)
  }
  return best
}

function cityMatchesCountryQuery(c: TimeCity, q: string): boolean {
  const country = norm(c.country || '')
  const countryEn = norm(c.countryEn || '')
  if (country && (country === q || (q.length >= 1 && country.startsWith(q)))) return true
  if (countryEn && (countryEn === q || (q.length >= 2 && countryEn.startsWith(q))))
    return true
  return countryFields(c).some((a) => {
    if (a === q) return true
    // meiguo / united… 前缀；短码仅允许精确（us/uk/cn）
    if (a.length >= 3 && q.length >= 2 && a.startsWith(q)) return true
    return false
  })
}

function isCountryQuery(queryRaw: string): boolean {
  const q = norm(queryRaw)
  if (!q || q.length < 2) return false
  const hits = CITY_CATALOG.filter((c) => cityMatchesCountryQuery(c, q))
  if (hits.length < 2) return false
  // 至少两座不同城市同属一国联想，才当国家搜索
  const countries = new Set(
    hits.map((c) => norm(c.country || '') || norm(c.countryEn || '')).filter(Boolean),
  )
  return countries.size === 1 && hits.length >= 2
}

/**
 * 城市/时区搜索：中文、拼音、英文、模糊子序列；
 * 输入国家名时联想该国主要城市。
 */
export function searchCityCatalog(query: string): TimeCity[] {
  const raw = query.trim()
  if (!raw) return []
  const q = norm(raw)

  // 国家联想：只返回该国城市（保留同区不同城）
  if (isCountryQuery(raw)) {
    const seed = CITY_CATALOG.filter((c) => cityMatchesCountryQuery(c, q))
    const countryKeys = new Set(
      seed
        .map((c) => norm(c.country || '') || norm(c.countryEn || ''))
        .filter(Boolean),
    )
    return CITY_CATALOG.filter((c) => {
      const key = norm(c.country || '') || norm(c.countryEn || '')
      return Boolean(key && countryKeys.has(key))
    })
      .sort((a, b) => a.name.localeCompare(b.name, 'zh'))
      .slice(0, 12)
  }

  const scored = CITY_CATALOG.map((c) => ({ c, score: scoreCity(raw, c) }))
    .filter((x) => x.score > 0)
    .sort((a, b) => b.score - a.score || a.c.name.localeCompare(b.c.name, 'zh'))

  // 普通搜索：同 IANA 只留分最高，避免上海/北京同区刷屏
  const zoneSeen = new Set<string>()
  const out: TimeCity[] = []
  for (const { c } of scored) {
    if (zoneSeen.has(c.timeZone)) continue
    zoneSeen.add(c.timeZone)
    out.push(c)
    if (out.length >= 12) break
  }
  return out
}

function partsInZone(now: Date, timeZone: string, hour12: boolean, withSeconds: boolean) {
  const opts: Intl.DateTimeFormatOptions = {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
    hour12,
    weekday: 'short',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }
  if (withSeconds) opts.second = '2-digit'
  const fmt = new Intl.DateTimeFormat('zh-CN', opts)
  const bag: Record<string, string> = {}
  for (const p of fmt.formatToParts(now)) {
    if (p.type !== 'literal') bag[p.type] = p.value
  }
  return bag
}

export function formatClockTime(
  now: Date,
  timeZone: string,
  prefs: TimeDisplayPrefs,
): string {
  const bag = partsInZone(now, timeZone, !prefs.hour24, prefs.showSeconds)
  const h = bag.hour || '00'
  const m = bag.minute || '00'
  const s = bag.second || '00'
  if (prefs.hour24) {
    return prefs.showSeconds ? `${h}:${m}:${s}` : `${h}:${m}`
  }
  const dayPeriod = bag.dayPeriod || ''
  const core = prefs.showSeconds ? `${h}:${m}:${s}` : `${h}:${m}`
  return dayPeriod ? `${core} ${dayPeriod}` : core
}

export function formatClockDate(now: Date, timeZone: string): string {
  const bag = partsInZone(now, timeZone, true, false)
  const wd = bag.weekday || ''
  return `${bag.year}-${bag.month}-${bag.day} ${wd}`.trim()
}

/** 该时区相对 UTC 的当前偏移文案，如 UTC+8 / UTC+1（自动含夏令时） */
export function formatUtcOffset(now: Date, timeZone: string): string {
  try {
    const fmt = new Intl.DateTimeFormat('en-US', {
      timeZone,
      timeZoneName: 'shortOffset',
    })
    const name = fmt.formatToParts(now).find((p) => p.type === 'timeZoneName')?.value || ''
    // "GMT+8" / "GMT+5:30" → UTC+8
    const m = name.replace(/^GMT/, 'UTC').replace('UTC', 'UTC')
    if (/^UTC[+-]/.test(m)) return m.replace('UTC+', 'UTC+').replace(/:00$/, '')
    // 回退：用时差分钟推
    const mins = zoneOffsetMinutes(now, timeZone)
    const sign = mins >= 0 ? '+' : '-'
    const abs = Math.abs(mins)
    const hh = Math.floor(abs / 60)
    const mm = abs % 60
    return mm ? `UTC${sign}${hh}:${String(mm).padStart(2, '0')}` : `UTC${sign}${hh}`
  } catch {
    return 'UTC'
  }
}

export function zoneOffsetMinutes(now: Date, timeZone: string): number {
  const dtf = new Intl.DateTimeFormat('en-US', {
    timeZone,
    timeZoneName: 'longOffset',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  })
  const parts = dtf.formatToParts(now)
  const tz = parts.find((p) => p.type === 'timeZoneName')?.value || ''
  const m = tz.match(/GMT([+-])(\d{1,2})(?::(\d{2}))?/)
  if (!m) {
    // shortOffset 备选
    const short = new Intl.DateTimeFormat('en-US', {
      timeZone,
      timeZoneName: 'shortOffset',
    })
      .formatToParts(now)
      .find((p) => p.type === 'timeZoneName')?.value || ''
    const s = short.match(/GMT([+-])(\d{1,2})(?::(\d{2}))?/)
    if (!s) return 0
    const sign = s[1] === '-' ? -1 : 1
    return sign * (Number(s[2]) * 60 + Number(s[3] || 0))
  }
  const sign = m[1] === '-' ? -1 : 1
  return sign * (Number(m[2]) * 60 + Number(m[3] || 0))
}

export function formatRelativeToLocal(
  now: Date,
  timeZone: string,
  localZone = LOCAL_TIME_ZONE,
): string {
  const diff = zoneOffsetMinutes(now, timeZone) - zoneOffsetMinutes(now, localZone)
  if (diff === 0) return '与本地相同'
  const sign = diff > 0 ? '+' : '-'
  const abs = Math.abs(diff)
  const hh = Math.floor(abs / 60)
  const mm = abs % 60
  if (mm) return `比本地 ${sign}${hh} 小时 ${mm} 分`
  return `比本地 ${sign}${hh} 小时`
}

