import { computed, ref, watch, type Ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  listFollowups,
  syncFollowups,
  setFollowupDone,
  setFollowupRemind,
  type MeetingFollowupVo,
} from '@/api/followup'
import { extractFollowups, type MeetingFollowup } from '@/components/meeting/meetingFollowups'

const FOLLOW_KEY = 'wt.meetingFollowups.v1'

function readLocalDone(): Record<string, Record<string, true>> {
  try {
    const parsed = JSON.parse(localStorage.getItem(FOLLOW_KEY) || '{}')
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

function writeLocalDone(meetingId: number, done: Record<string, true>) {
  const all = readLocalDone()
  all[String(meetingId)] = done
  localStorage.setItem(FOLLOW_KEY, JSON.stringify(all))
}

/**
 * 会后跟进：优先服务端持久化，旧云端无接口时回落到本机完成态。
 * 责任人/时限缺失时保持「未注明」，不编造。
 */
export function useMeetingFollowups(meetingId: Ref<number> | (() => number), minutesBody: Ref<string>) {
  const idOf = typeof meetingId === 'function' ? meetingId : () => meetingId.value
  const savedFollowups = ref<MeetingFollowupVo[]>([])
  const followDone = ref<Record<string, true>>({})
  const followRemind = ref<Record<string, string>>({})
  const followFilter = ref<'open' | 'resolution' | 'todo' | 'all'>('open')
  let followServer = true

  const extractedFollowups = computed(() => extractFollowups(minutesBody.value))

  function applySaved(rows: MeetingFollowupVo[]) {
    savedFollowups.value = rows
    const done: Record<string, true> = {}
    const remind: Record<string, string> = {}
    for (const row of rows) {
      if (row.done) done[row.id] = true
      if (row.remindAt) remind[row.id] = row.remindAt
    }
    followDone.value = done
    followRemind.value = remind
  }

  async function loadFollowups() {
    const mid = idOf()
    followDone.value = readLocalDone()[String(mid)] || {}
    if (!mid || mid <= 0) return
    try {
      const res = await listFollowups(mid)
      applySaved(res.data || [])
      followServer = true
    } catch {
      followServer = false
    }
  }

  async function persistExtracted() {
    const mid = idOf()
    if (!followServer || !mid || mid <= 0) return
    const items = extractedFollowups.value
    if (!items.length) return
    try {
      const res = await syncFollowups(
        mid,
        items.map((item) => ({
          id: item.id,
          kind: item.kind,
          owner: item.owner,
          matter: item.matter,
          due: item.due,
        })),
      )
      applySaved(res.data || [])
    } catch {
      followServer = false
    }
  }

  const followups = computed<MeetingFollowup[]>(() => {
    if (savedFollowups.value.length) {
      return savedFollowups.value.map((row) => ({
        id: row.id,
        kind: row.kind === 'resolution' ? 'resolution' : 'todo',
        owner: row.owner || '未注明',
        matter: row.matter,
        due: row.due || '未注明',
      }))
    }
    return extractedFollowups.value
  })

  function visibleFollow(item: MeetingFollowup) {
    if (followFilter.value === 'open') return !followDone.value[item.id]
    if (followFilter.value === 'all') return true
    return item.kind === followFilter.value
  }

  const visibleFollowups = computed(() => followups.value.filter(visibleFollow))
  const openFollowupCount = computed(() => followups.value.filter((item) => !followDone.value[item.id]).length)

  async function toggleFollowup(id: string) {
    const mid = idOf()
    const nextDone = !followDone.value[id]
    const next = { ...followDone.value }
    if (nextDone) next[id] = true
    else delete next[id]
    followDone.value = next
    writeLocalDone(mid, next)
    if (!followServer || mid <= 0) return
    try {
      await setFollowupDone(mid, id, nextDone)
    } catch {
      followServer = false
    }
  }

  async function remindFollowup(id: string) {
    const mid = idOf()
    const at = new Date(Date.now() + 60 * 60 * 1000).toISOString()
    followRemind.value = { ...followRemind.value, [id]: at }
    if (!followServer || mid <= 0) {
      ElMessage.success('已在本机记下 1 小时后提醒')
      return
    }
    try {
      await setFollowupRemind(mid, id, at)
      ElMessage.success('已设置 1 小时后提醒')
    } catch {
      followServer = false
      ElMessage.warning('提醒没有写到服务器，先记在本机')
    }
  }

  function followupText(item: MeetingFollowup) {
    const kind = item.kind === 'resolution' ? '决议' : '待办'
    const status = followDone.value[item.id] ? '已跟进' : '未跟进'
    return `【${kind}】${item.matter}\n责任人：${item.owner}\n时限：${item.due}\n状态：${status}`
  }

  watch(() => idOf(), loadFollowups, { immediate: true })
  watch(minutesBody, () => {
    void persistExtracted()
  })

  return {
    followups,
    followDone,
    followRemind,
    followFilter,
    visibleFollowups,
    openFollowupCount,
    toggleFollowup,
    remindFollowup,
    followupText,
    loadFollowups,
  }
}
