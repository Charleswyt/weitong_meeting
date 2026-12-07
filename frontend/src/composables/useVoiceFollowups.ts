import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { listFollowups, setFollowupDone, syncFollowups } from '@/api/followup'
import { FollowupTracker, UNSET, type LiveFollowup } from '@/utils/liveFollowups'
import { copyText } from '@/utils/clipboard'

/** 会议助手转写出的一句话（at 为秒）。 */
export interface SpokenLine {
  id: number
  speaker: string
  text: string
  at: number
}

type FollowupStatus = 'new' | 'saved' | 'dismissed'

interface Options {
  meetingId: () => number
  /** 会议助手当前的转写列表 */
  captions: () => SpokenLine[]
  selfName: () => string
  /** 对方（其他在会成员）的显示名 */
  peerNames: () => string[]
}

/**
 * 语音对讲里的「决议与待办」：盯着会议助手的转写，一句一句喂给识别器，
 * 边聊边出「责任人 / 事项 / 时限」。识别结果都是「待确认」，由人点确认才写进会后跟进
 * （与会议助手里的「会后跟进」是同一份数据）。
 */
export function useVoiceFollowups(opts: Options) {
  const version = ref(0)
  const status = ref<Record<string, FollowupStatus>>({})
  const done = ref<Record<string, true>>({})
  const busy = ref(false)

  const tracker = new FollowupTracker(() => {
    const self = opts.selfName() || '我'
    return { self, names: [self, ...opts.peerNames()] }
  })

  function bump() {
    version.value++
  }

  const visible = computed(() => {
    void version.value
    return tracker.items
      .map((it) => ({ ...it, status: status.value[it.id] || ('new' as FollowupStatus), done: !!done.value[it.id] }))
      .filter((r) => r.status !== 'dismissed')
  })
  const pending = computed(() => visible.value.filter((r) => r.status === 'new'))
  const resolutionCount = computed(() => visible.value.filter((r) => r.kind === 'resolution').length)
  const todoCount = computed(() => visible.value.filter((r) => r.kind === 'todo').length)

  // 转写 → 识别。句子被转写服务修订时 id 不变、文本变了：全量再喂一遍，识别器自己按「id + 文本」去重。
  function feed() {
    let changed = false
    for (const c of opts.captions()) {
      if (!c || typeof c.text !== 'string') continue
      const out = tracker.feed({ id: c.id, speaker: c.speaker, text: c.text, at: (c.at || 0) * 1000 || Date.now() })
      if (out.length) changed = true
    }
    if (changed) bump()
  }

  watch(
    () => {
      const l = opts.captions()
      const last = l[l.length - 1]
      return `${l.length}:${last?.id ?? 0}:${last?.text ?? ''}`
    },
    feed,
    { immediate: true },
  )

  function find(id: string) {
    return tracker.items.find((i) => i.id === id)
  }

  const canPersist = () => opts.meetingId() > 0

  // 刷新页面后，之前确认过的条目（同一件事 id 稳定）仍显示「已记录」，不会要人再点一遍。
  let loadedSaved = false
  async function loadSaved() {
    if (!canPersist()) return
    try {
      const res = await listFollowups(opts.meetingId())
      const st = { ...status.value }
      const dn = { ...done.value }
      for (const row of res.data || []) {
        if (!find(row.id)) continue
        st[row.id] = 'saved'
        if (row.done) dn[row.id] = true
      }
      status.value = st
      done.value = dn
    } catch {
      /* 旧云端没有接口：只是少了「已记录」标记 */
    }
  }
  watch(version, () => {
    if (tracker.items.length && !loadedSaved) {
      loadedSaved = true
      void loadSaved()
    }
  })

  async function persist(items: LiveFollowup[]) {
    if (!canPersist() || !items.length) return
    await syncFollowups(
      opts.meetingId(),
      items.map((i) => ({ id: i.id, kind: i.kind, owner: i.owner, matter: i.matter, due: i.due })),
    )
  }

  async function confirm(ids: string[]) {
    const targets = ids.map(find).filter((x): x is LiveFollowup => !!x)
    if (!targets.length) return
    busy.value = true
    try {
      if (canPersist()) {
        await persist(targets)
        ElMessage.success(targets.length > 1 ? `已记录 ${targets.length} 项到会后跟进` : '已记录到会后跟进')
      } else {
        ElMessage.success('已在本机标记确认')
      }
      const next = { ...status.value }
      for (const t of targets) next[t.id] = 'saved'
      status.value = next
    } catch {
      ElMessage.warning('没能写到服务器，稍后再点一次确认')
    } finally {
      busy.value = false
    }
  }

  const confirmAll = () => confirm(pending.value.map((r) => r.id))

  function dismiss(id: string) {
    status.value = { ...status.value, [id]: 'dismissed' }
  }

  async function toggleDone(id: string) {
    const next = !done.value[id]
    const d = { ...done.value }
    if (next) d[id] = true
    else delete d[id]
    done.value = d
    if (canPersist() && status.value[id] === 'saved') {
      try {
        await setFollowupDone(opts.meetingId(), id, next)
      } catch {
        /* 跟进完成态写不上服务器不打断 */
      }
    }
  }

  /** 改责任人 / 时限 / 事项。已确认过的同步更新服务器。 */
  async function edit(id: string, field: 'owner' | 'due' | 'matter', value: string) {
    const it = find(id)
    if (!it) return
    const v = value.trim()
    if (field === 'matter' && !v) return
    it[field] = field === 'matter' ? v : v || UNSET
    if (field === 'owner') it.ownerFrom = v ? 'named' : 'unknown'
    bump()
    if (status.value[id] === 'saved') {
      try {
        await persist([it])
      } catch {
        ElMessage.warning('修改没能写到服务器')
      }
    }
  }

  async function copyAll() {
    if (!visible.value.length) return
    const text = visible.value
      .map((i) => `【${i.kind === 'resolution' ? '决议' : '待办'}】${i.matter}\n责任人：${i.owner}\n时限：${i.due}`)
      .join('\n\n')
    if (await copyText(text)) ElMessage.success('已复制')
    else ElMessage.warning('复制失败，请手动选择文字')
  }

  return { visible, pending, resolutionCount, todoCount, busy, confirm, confirmAll, dismiss, toggleDone, edit, copyAll }
}
