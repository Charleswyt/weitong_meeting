import { ElNotification } from 'element-plus'
import type { Router } from 'vue-router'
import { listClassReminders, type ClassReminderVo } from '@/api/classroom'
import { useMeetingStore } from '@/store/meeting'
import { enterLesson } from '@/utils/classEnter'

// 培训课堂提醒：上课前 / 上课中 / 下课前 / 签到 / 作业。
// 后端每次轮询按「现在」算出该提醒谁，这里只负责：去重（同一条只弹一次）+ 弹出 + 点击跳转。
// 去重表放 localStorage：刷新页面、开多个标签页都不会把同一条再弹一遍。

const SEEN_KEY = 'weitong.classReminded'
const KEEP_MS = 3 * 24 * 3600_000
const POLL_MS = 30_000

function loadSeen(): Record<string, number> {
  try {
    const raw = JSON.parse(localStorage.getItem(SEEN_KEY) || '{}')
    return raw && typeof raw === 'object' ? raw : {}
  } catch {
    return {}
  }
}

function saveSeen(seen: Record<string, number>) {
  const cutoff = Date.now() - KEEP_MS
  for (const k of Object.keys(seen)) if (seen[k] < cutoff) delete seen[k]
  try {
    localStorage.setItem(SEEN_KEY, JSON.stringify(seen))
  } catch {
    // 存不下就算了：最多多弹一次
  }
}

const TYPE_OF: Record<ClassReminderVo['kind'], 'success' | 'info' | 'warning'> = {
  lesson_start: 'warning',
  lesson_live: 'success',
  lesson_end: 'warning',
  checkin_open: 'success',
  homework_new: 'info',
  homework_due: 'warning',
  homework_graded: 'success',
}

// 已经在这场课里时，开课 / 签到的提醒是多余的（课堂面板自己会弹），直接标记已读。
const IN_MEETING_QUIET: ReadonlySet<ClassReminderVo['kind']> = new Set(['lesson_start', 'lesson_live', 'checkin_open'])

export function useClassReminders(router: Router, hasToken: () => boolean) {
  const meetingStore = useMeetingStore()
  let timer: number | null = null
  let running = false

  function jump(r: ClassReminderVo) {
    if (r.kind.startsWith('homework') && r.courseId) {
      void router.push(`/classroom/${r.courseId}`)
    } else if (r.meetingId) {
      void enterLesson(router, { meetingId: r.meetingId, meetingNo: '', state: 'upcoming' })
    } else {
      void router.push('/classroom')
    }
  }

  function browserNotify(r: ClassReminderVo) {
    try {
      // 只在用户早先已授权时才发系统通知，不在这里主动弹授权框。
      if (typeof Notification === 'undefined' || Notification.permission !== 'granted' || !document.hidden) return
      const n = new Notification(r.title, { body: r.message, tag: r.key })
      n.onclick = () => {
        window.focus()
        jump(r)
        n.close()
      }
    } catch {
      // 系统通知不可用时只用页内通知
    }
  }

  async function poll() {
    if (running || !hasToken()) return
    running = true
    try {
      const list = await listClassReminders()
      if (!list.length) return
      const seen = loadSeen()
      let changed = false
      for (const r of list) {
        if (!r.key || seen[r.key]) continue
        seen[r.key] = Date.now()
        changed = true
        const inThisMeeting = !!r.meetingId && String(meetingStore.meetingId) === String(r.meetingId)
        if (inThisMeeting && IN_MEETING_QUIET.has(r.kind)) continue
        ElNotification({
          title: r.title,
          message: r.message,
          type: TYPE_OF[r.kind] || 'info',
          duration: r.kind === 'lesson_start' || r.kind === 'lesson_end' ? 12_000 : 8_000,
          position: 'top-right',
          onClick: () => jump(r),
        })
        browserNotify(r)
      }
      if (changed) saveSeen(seen)
    } catch {
      // 旧云端没有课堂接口，或网络抖动：静默，下一轮再试
    } finally {
      running = false
    }
  }

  function start() {
    if (timer !== null) return
    void poll()
    timer = window.setInterval(() => void poll(), POLL_MS)
  }

  function stop() {
    if (timer !== null) {
      window.clearInterval(timer)
      timer = null
    }
  }

  return { start, stop }
}
