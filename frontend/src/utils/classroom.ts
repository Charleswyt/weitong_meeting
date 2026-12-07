import type { CheckinStatus, ClassLessonVo, LessonState } from '@/api/classroom'
import { businessClock, businessDayKey, businessWeekdayLabel } from '@/utils/time'

// ---- 文案 ----

export function stateLabel(s: LessonState): string {
  switch (s) {
    case 'live':
      return '上课中'
    case 'finished':
      return '已下课'
    case 'canceled':
      return '已取消'
    default:
      return '待上课'
  }
}

export function checkinLabel(s?: CheckinStatus | '' | null): string {
  switch (s) {
    case 'present':
      return '已到'
    case 'late':
      return '迟到'
    case 'leave':
      return '请假'
    case 'absent':
      return '未到'
    default:
      return '未签到'
  }
}

export const CHECKIN_CHOICES: Array<{ value: CheckinStatus; label: string }> = [
  { value: 'present', label: '已到' },
  { value: 'late', label: '迟到' },
  { value: 'leave', label: '请假' },
  { value: 'absent', label: '缺勤' },
]

// ---- 时间 ----

export function lessonRange(l: Pick<ClassLessonVo, 'startTime' | 'endTime'>): string {
  return `${businessClock(l.startTime)}–${businessClock(l.endTime)}`
}

/** 「12月6日 周日」 */
export function dayHeading(key: string): string {
  const [, m, d] = key.split('-')
  return `${Number(m)}月${Number(d)}日 ${businessWeekdayLabel(key + 'T12:00:00+08:00')}`
}

export function lessonDayKey(l: Pick<ClassLessonVo, 'startTime'>): string {
  return businessDayKey(l.startTime)
}

/** 毫秒 → mm:ss；超过一小时带上小时。负数按 0。 */
export function clock(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000))
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  const p = (n: number) => String(n).padStart(2, '0')
  return h > 0 ? `${h}:${p(m)}:${p(s)}` : `${p(m)}:${p(s)}`
}

/** 「3 天后 / 2 小时后 / 10 分钟后」；已过去返回空串。 */
export function untilText(iso: string, now = Date.now()): string {
  const diff = new Date(iso).getTime() - now
  if (!Number.isFinite(diff) || diff <= 0) return ''
  const min = Math.ceil(diff / 60_000)
  if (min < 60) return `${min} 分钟后`
  const hour = Math.floor(min / 60)
  if (hour < 24) return `${hour} 小时${min % 60 ? ` ${min % 60} 分钟` : ''}后`
  return `${Math.floor(hour / 24)} 天后`
}

// ---- 墙钟字符串运算 ----
// 表单里的时间是「业务时区墙钟」字符串（YYYY-MM-DD HH:mm:ss），服务端按同一时区解析。
// 排课要做加天数、取星期，这里全程用 UTC 字段做纯日历运算，避免被浏览器所在时区带偏。

const WALL_RE = /^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?/

export function parseWall(wall: string): number | null {
  const m = WALL_RE.exec(String(wall || '').trim())
  if (!m) return null
  return Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5], +(m[6] || 0))
}

export function formatWall(ms: number): string {
  const d = new Date(ms)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getUTCFullYear()}-${p(d.getUTCMonth() + 1)}-${p(d.getUTCDate())} ${p(d.getUTCHours())}:${p(d.getUTCMinutes())}:${p(d.getUTCSeconds())}`
}

/** 当前业务时区墙钟（给「必须晚于现在」的校验用）。 */
export function nowWall(): string {
  const [date, time] = new Date().toLocaleString('sv-SE', { timeZone: 'Asia/Shanghai' }).split(' ')
  return `${date} ${time}`
}

/** 星期：0=周日 … 6=周六 */
export function wallWeekday(wall: string): number {
  const ms = parseWall(wall)
  return ms === null ? 0 : new Date(ms).getUTCDay()
}

/**
 * 从 start 起，按给定星期（0-6）重复，生成 count 个开始时间（同一时刻）。
 * weekdays 为空时只生成 start 本身。
 */
export function repeatWeekly(start: string, weekdays: number[], count: number): string[] {
  const base = parseWall(start)
  if (base === null || count <= 0) return []
  const set = new Set(weekdays)
  if (!set.size) return [formatWall(base)]
  const out: string[] = []
  for (let i = 0; i < 400 && out.length < count; i++) {
    const ms = base + i * 86_400_000
    if (set.has(new Date(ms).getUTCDay())) out.push(formatWall(ms))
  }
  return out
}

export const WEEKDAY_CHIPS = [
  { value: 1, label: '一' },
  { value: 2, label: '二' },
  { value: 3, label: '三' },
  { value: 4, label: '四' },
  { value: 5, label: '五' },
  { value: 6, label: '六' },
  { value: 0, label: '日' },
]

/** 一周（周一起）的 7 个日期 key，anchor 为该周任意一天的 key。 */
export function weekKeys(anchorKey: string): string[] {
  const ms = parseWall(anchorKey + ' 12:00:00')
  if (ms === null) return []
  const dow = (new Date(ms).getUTCDay() + 6) % 7 // 周一 = 0
  const monday = ms - dow * 86_400_000
  return Array.from({ length: 7 }, (_, i) => formatWall(monday + i * 86_400_000).slice(0, 10))
}

export function addDaysKey(key: string, days: number): string {
  const ms = parseWall(key + ' 12:00:00')
  return ms === null ? key : formatWall(ms + days * 86_400_000).slice(0, 10)
}

export function todayKey(): string {
  return nowWall().slice(0, 10)
}

/** 日期选择器：今天之前的日子不可选。 */
export function disabledPastDate(date: Date): boolean {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return date.getTime() < today.getTime()
}
