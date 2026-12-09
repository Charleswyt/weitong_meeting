import { sitePath } from '@/utils/sitePath'
import { ref, onUnmounted } from 'vue'
import { getMeetingState } from '@/api/meeting'
import type { ParticipantVo, StreamVo, MeetingStateVo, InvitedVo, TalkFloor, TalkResult, LobbyEntry, InterviewQueueRes } from '@/api/meeting'
import { ApiError } from '@/utils/request'
import { useMeetingStore } from '@/store/meeting'
import type { ChatMessageVo } from '@/api/chat'
import type { ClassWsEvent } from '@/api/classroom'

import type { components } from '@/types/api.gen'

/**
 * 接收帧的信封。契约里 `WsEvent` 恒两键（`hub.go:22-25`，均无 omitempty，
 * 所以 `data` 为 nil 时线上是 `"data":null` 而不是缺键）。
 * 这里按 `type` 收成判别联合 —— 以前是 `data: any`，等于把九类帧的形状全交给运行时。
 */
export type WsEvent =
  | { type: 'participants'; data: components['schemas']['WsParticipantsData'] }
  | { type: 'meeting'; data: components['schemas']['WsMeetingData'] }
  | { type: 'streams'; data: components['schemas']['WsStreamsData'] }
  | { type: 'chat'; data: components['schemas']['WsChatData'] }
  | { type: 'time'; data: components['schemas']['WsTimeData'] }
  | { type: 'speaking'; data: components['schemas']['WsSpeakingDown'] }
  | { type: 'talk'; data: TalkFloor }
  | { type: 'hand'; data: { participantId?: string; raised?: boolean } }
  | { type: 'hands'; data: { ids?: string[] } }
  | { type: 'react'; data: { participantId?: string; emoji?: string } }
  | { type: 'ink'; data: { op?: string; stroke?: InkStroke; strokes?: InkStroke[] } }
  | { type: 'laser'; data: { participantId?: string; on?: boolean; x?: number; y?: number } }
  | { type: 'mark'; data: { enabled?: boolean; text?: string; layout?: string } }
  | { type: 'lobby'; data: { entries?: LobbyEntry[] } }
  | { type: 'lobby_decision'; data: { userId?: number; decision?: string } }
  | { type: 'talk_result'; data: TalkResult }
  | { type: 'mute_all'; data: { byUserId?: number } }
  | { type: 'kicked'; data: { meetingId?: number; reason?: string } }
  | { type: 'title_changed'; data: { meetingId?: number; title?: string; byName?: string } }
  | { type: 'title_change_request'; data: { meetingId?: number; requestId?: string; requesterName?: string; newTitle?: string } }
  | { type: 'title_change_result'; data: { meetingId?: number; approved?: boolean; title?: string } }
  | { type: 'member_renamed'; data: { meetingId?: number; participantId?: string; displayName?: string; scope?: string } }
  | { type: 'class'; data: ClassWsEvent }
  | { type: 'interview_queue'; data: InterviewQueueRes }
  // 未知 type 后端静默丢（`hub.go:456-462`），所以这里必须容得下没见过的帧
  | { type: string; data: null }

/**
 * 聊天帧。〔与 REST 的 `ChatMessageVo` **不是一回事**，两处都不同〕
 * 键名这里叫 `senderNodeType`（REST 是 `senderEndpointType`），
 * 且值已过 `NodeTypeOf` 归一成 `edge|cloud`，而 REST 是三方原值透传（`ship`/`shore`/…）。
 * 所以两条通道不能共用一个类型 —— 见契约 `WsChatData` 的说明。
 */
export type ChatEvent = components['schemas']['WsChatData']

export interface InkStroke {
  tool: string
  color: string
  width: number
  points: Array<{ x: number; y: number }>
  text?: string
}

/**
 * 聊天列表里的一行。〔这是接线时暴露出来的真分叉，不是类型体操〕
 * 同一个列表装着**两种来源、两种形状**：进会时 `GET /chat/messages` 拉的历史是 `ChatMessageVo`
 * （带 `senderEndpointType`，三方原值），会中 WS 推进来的是 `ChatEvent`（带 `senderNodeType`，已归一）。
 * 原先列表类型写成 `ChatEvent[]`、并在 push 处 `as ChatEvent` 硬掰，所以 REST 历史那条
 * 其实**没有** `senderNodeType` 这件事被静音了 —— 而面板只读 id/senderName/sentAt/text，
 * 那个侧别字段**全仓无人消费**（已 grep 确认）。
 * 所以这里如实收成联合，而不是给某一侧补一个假字段。
 */
export type ChatLine = ChatMessageVo | ChatEvent

const MAX_RECONNECT_DELAY = 15000
// 断开多久才把徽标升成"已断开"：重连退避最长就是 15 秒，链路抖一下立刻挂"连接断开"
// 既吓人也不如实（媒体腿是浏览器直连三方，状态通道断了画面照样在动）。
const DEGRADE_AFTER_MS = 8000

export function useWebSocket() {
  const meetingStore = useMeetingStore()
  const connected = ref(false)
  const degraded = ref(false)
  const participants = ref<ParticipantVo[]>([])
  const invited = ref<InvitedVo[]>([])
  const streams = ref<StreamVo[]>([])
  const messages = ref<ChatLine[]>([])
  const speakingMap = ref<Record<string, boolean>>({})
  const serverTime = ref(0)
  const clockDriftMs = ref(0)

  let ws: WebSocket | null = null
  let reconnectTimer: number | null = null
  let degradeTimer: number | null = null
  let reconnectDelay = 1000
  let closedByUs = false
  let currentMeetingId = 0
  let onMuteAllCb: (() => void) | null = null
  let onTalkCb: ((floor: TalkFloor) => void) | null = null
  let onHandCb: ((participantId: string, raised: boolean) => void) | null = null
  let onHandsCb: ((ids: string[]) => void) | null = null
  let onReactCb: ((participantId: string, emoji: string) => void) | null = null
  let onInkCb: ((data: { op?: string; stroke?: InkStroke; strokes?: InkStroke[] }) => void) | null = null
  let onLaserCb: ((data: { participantId?: string; on?: boolean; x?: number; y?: number }) => void) | null = null
  let onMarkCb: ((data: { enabled?: boolean; text?: string; layout?: 'br' | 'center' | 'tile' | 'diagonal' }) => void) | null = null
  let onLobbyCb: ((entries: LobbyEntry[]) => void) | null = null
  let onLobbyDecisionCb: ((userId: number, decision: string) => void) | null = null
  let onTalkResultCb: ((result: TalkResult) => void) | null = null
  const pendingTalk = new Map<string, (result: TalkResult) => void>()
  let onChatCb: ((msg: ChatLine) => void) | null = null
  let onKickedCb: ((reason: string) => void) | null = null
  let onReconnectedCb: (() => void) | null = null
  let onTitleChangedCb: ((payload: { title: string; byName?: string }) => void) | null = null
  let onTitleChangeRequestCb: ((payload: { requestId: string; requesterName: string; newTitle: string }) => void) | null = null
  let onTitleChangeResultCb: ((payload: { approved: boolean; title: string }) => void) | null = null
  let onMemberRenamedCb: ((payload: { participantId: string; displayName: string }) => void) | null = null
  let onClassCb: ((evt: ClassWsEvent) => void) | null = null
  let onInterviewQueueCb: ((res: InterviewQueueRes) => void) | null = null
  let hasOpenedOnce = false

  // 状态通道的三种真实形态：连着 / 断了但在重连 / 断了且已经持续一会儿（该说"画面可能不再更新"）。
  function markUp() {
    connected.value = true
    degraded.value = false
    meetingStore.wsConnected = true
    if (degradeTimer !== null) {
      clearTimeout(degradeTimer)
      degradeTimer = null
    }
  }

  function markDown() {
    connected.value = false
    meetingStore.wsConnected = false
    if (degradeTimer !== null) return
    degradeTimer = window.setTimeout(() => {
      degradeTimer = null
      if (!connected.value) degraded.value = true
    }, DEGRADE_AFTER_MS)
  }

  async function connect(meetingId: number) {
    if (!meetingId) return
    // ticket 是一次性的：每次建立连接都必须换一张新票，不能复用已消费的旧票。
    await meetingStore.refreshTicket()
    await open(meetingId)
  }

  async function open(meetingId: number) {
    currentMeetingId = meetingId
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const url = `${proto}//${location.host}${sitePath('/ws/v1/meeting')}?meetingId=${meetingId}&ticket=${encodeURIComponent(meetingStore.wsTicket)}`
    closedByUs = false
    ws = new WebSocket(url)

    ws.onopen = () => {
      const wasReconnect = hasOpenedOnce
      hasOpenedOnce = true
      markUp()
      reconnectDelay = 1000
      if (wasReconnect) onReconnectedCb?.()
    }

    ws.onmessage = (ev) => {
      let evt: WsEvent
      try {
        evt = JSON.parse(ev.data)
      } catch {
        return
      }
      // 契约说信封恒两键、`data` 无 omitempty —— 所以**服务端可以发来 `"data":null`**
      // （`hub.go:22-25`，Go 侧 `Data interface{}` 为 nil 时就是这个形状）。
      // 这不是防御性代码，是契约允许的一种取值：没有 payload 的帧对本端没有可应用的状态，直接丢。
      if (evt.data == null) return
      switch (evt.type) {
        case 'participants': {
          // 事件体是 {participants, invited}：等候入场靠 invited 与 participants 比对得出。
          const d = (evt.data || {}) as { participants?: ParticipantVo[]; invited?: InvitedVo[] }
          participants.value = d.participants || []
          invited.value = d.invited || []
          break
        }
        case 'meeting': {
          const s = evt.data as MeetingStateVo
          if (s && typeof s === 'object' && 'participants' in s) {
            participants.value = s.participants || []
            invited.value = s.invited || []
            streams.value = s.streams || []
            serverTime.value = s.serverTime
            clockDriftMs.value = s.clockDriftMs
          }
          meetingStore.applyState(s)
          break
        }
        case 'streams':
          streams.value = evt.data as StreamVo[]
          break
        case 'time':
          serverTime.value = evt.data.serverTime
          clockDriftMs.value = evt.data.clockDriftMs || 0
          break
        case 'chat':
          messages.value.push(evt.data)
          onChatCb?.(evt.data)
          break
        case 'speaking':
          speakingMap.value = { ...speakingMap.value, [evt.data.participantId]: !!evt.data.speaking }
          break
        case 'talk':
          if (evt.data) onTalkCb?.(evt.data as TalkFloor)
          break
        case 'talk_result': {
          const result = evt.data as TalkResult
          onTalkResultCb?.(result)
          if (result?.floor) onTalkCb?.(result.floor)
          const key = result?.requestId && pendingTalk.has(result.requestId)
            ? result.requestId
            : pendingTalk.keys().next().value
          if (key) {
            const resolve = pendingTalk.get(key)
            pendingTalk.delete(key)
            resolve?.(result)
          }
          break
        }
        case 'lobby': {
          const d = evt.data as { entries?: LobbyEntry[] }
          onLobbyCb?.(Array.isArray(d?.entries) ? d.entries : [])
          break
        }
        case 'lobby_decision': {
          const d = evt.data as { userId?: number; decision?: string }
          if (d?.userId && d.decision) onLobbyDecisionCb?.(d.userId, d.decision)
          break
        }
        case 'hand': {
          const d = evt.data as { participantId?: string; raised?: boolean }
          if (d?.participantId) onHandCb?.(d.participantId, !!d.raised)
          break
        }
        case 'hands': {
          const d = evt.data as { ids?: string[] }
          onHandsCb?.(Array.isArray(d?.ids) ? d.ids : [])
          break
        }
        case 'react': {
          const d = evt.data as { participantId?: string; emoji?: string }
          if (d?.participantId && d.emoji) onReactCb?.(d.participantId, d.emoji)
          break
        }
        case 'ink':
          onInkCb?.(evt.data as { op?: string; stroke?: InkStroke; strokes?: InkStroke[] })
          break
        case 'laser':
          onLaserCb?.(evt.data as { participantId?: string; on?: boolean; x?: number; y?: number })
          break
        case 'mark': {
          const d = evt.data as { enabled?: boolean; text?: string; layout?: string }
          const layout = d?.layout
          if (layout === 'br' || layout === 'center' || layout === 'tile' || layout === 'diagonal') {
            onMarkCb?.({ enabled: !!d.enabled, text: d.text || '', layout })
          }
          break
        }
        case 'mute_all':
          onMuteAllCb?.()
          break
        case 'kicked':
          onKickedCb?.(String((evt.data as { reason?: string })?.reason || '你已被主持人移出会议'))
          break
        case 'title_changed': {
          const d = evt.data as { title?: string; byName?: string } | null
          if (d?.title) onTitleChangedCb?.({ title: d.title, byName: d.byName })
          break
        }
        case 'title_change_request': {
          const d = evt.data as { requestId?: string; requesterName?: string; newTitle?: string } | null
          if (d?.requestId && d?.newTitle) {
            onTitleChangeRequestCb?.({
              requestId: d.requestId,
              requesterName: d.requesterName || '参会成员',
              newTitle: d.newTitle,
            })
          }
          break
        }
        case 'title_change_result': {
          const d = evt.data as { approved?: boolean; title?: string } | null
          if (d) onTitleChangeResultCb?.({ approved: !!d.approved, title: d.title || '' })
          break
        }
        case 'member_renamed': {
          const d = evt.data as { participantId?: string; displayName?: string } | null
          if (d?.participantId && d?.displayName) {
            onMemberRenamedCb?.({ participantId: d.participantId, displayName: d.displayName })
          }
          break
        }
        case 'class': {
          const d = evt.data as ClassWsEvent | null
          if (d?.action) onClassCb?.(d)
          break
        }
        case 'interview_queue': {
          const d = evt.data as InterviewQueueRes | null
          if (d) onInterviewQueueCb?.(d)
          break
        }
      }
    }

    ws.onclose = () => {
      markDown()
      if (!closedByUs) scheduleReconnect()
    }

    ws.onerror = () => {
      markDown()
    }
  }

  async function scheduleReconnect() {
    if (reconnectTimer !== null || !currentMeetingId) return
    // 会话态已清（会议结束/已离会）还重连，就是拿一张空票去敲关掉的门：
    // 后端回「请先加入会议」，前端因此弹错误窗并把页面留在会中。
    if (!meetingStore.inMeeting) {
      disconnect()
      return
    }
    reconnectTimer = window.setTimeout(async () => {
      reconnectTimer = null
      if (!meetingStore.inMeeting) return
      try {
        // 服务端已经没有这场会（后端重启、房间被回收）时，无限重连只会把用户留在会中页
        // 对着"状态通道断开"。按机器码判定；链路抖动拿不到响应时仍继续重连。
        const gone = await getMeetingState(currentMeetingId, true)
          .then(() => false)
          .catch((e) => e instanceof ApiError && e.reason === 'not_in_meeting')
        if (gone) {
          meetingStore.clear()
          disconnect()
          return
        }
        await meetingStore.refreshTicket()
        await open(currentMeetingId)
      } catch {
        // 一次尝试失败（后端正在重启、票据接口报错）绝不能终止整条重连链：
        // 之前这里不 catch，抛一次就再也不会重连，用户永远停在会中页。
      }
      scheduleReconnect()
    }, reconnectDelay)
    reconnectDelay = Math.min(reconnectDelay * 2, MAX_RECONNECT_DELAY)
  }

  function send(type: 'media' | 'chat' | 'speaking' | 'telemetry' | 'hand' | 'react' | 'ink' | 'laser' | 'mark' | 'talk', data: any) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type, data }))
      return true
    }
    return false
  }

  function requestTalk(body: {
    action: 'peek' | 'configure' | 'acquire' | 'release'
    scope?: string
    duplex?: string
    audience?: string[]
    force?: boolean
  }): Promise<TalkResult | null> {
    if (!ws || ws.readyState !== WebSocket.OPEN) return Promise.resolve(null)
    const requestId = `${body.action}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    return new Promise((resolve) => {
      const timer = window.setTimeout(() => {
        pendingTalk.delete(requestId)
        resolve(null)
      }, 4000)
      pendingTalk.set(requestId, (result) => {
        window.clearTimeout(timer)
        resolve(result)
      })
      if (!send('talk', { ...body, requestId })) {
        window.clearTimeout(timer)
        pendingTalk.delete(requestId)
        resolve(null)
      }
    })
  }

  // sendChat 只投递；显示统一走服务端回推的 chat 事件，避免本地乐观副本与回显重复。
  async function sendChat(text: string) {
    const clientMessageId = `c-${Date.now()}-${Math.floor(performance.now())}`
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      throw new Error('连接已断开，无法发送')
    }
    send('chat', { text, clientMessageId })
  }

  function disconnect() {
    closedByUs = true
    if (reconnectTimer !== null) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (degradeTimer !== null) {
      clearTimeout(degradeTimer)
      degradeTimer = null
    }
    if (ws) {
      ws.onclose = null
      ws.close()
      ws = null
    }
    connected.value = false
    degraded.value = false
    meetingStore.wsConnected = false
  }

  async function reconnectNow() {
    if (!currentMeetingId || !meetingStore.inMeeting) return
    if (reconnectTimer !== null) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      try {
        ws.onclose = null
        ws.close()
      } catch { /* ignore */ }
      ws = null
    }
    reconnectDelay = 1000
    await connect(currentMeetingId)
  }

  function onMuteAll(cb: () => void) { onMuteAllCb = cb }
  function onTalk(cb: (floor: TalkFloor) => void) { onTalkCb = cb }
  function onHand(cb: (participantId: string, raised: boolean) => void) { onHandCb = cb }
  function onHands(cb: (ids: string[]) => void) { onHandsCb = cb }
  function onReact(cb: (participantId: string, emoji: string) => void) { onReactCb = cb }
  function onInk(cb: (data: { op?: string; stroke?: InkStroke; strokes?: InkStroke[] }) => void) { onInkCb = cb }
  function onLaser(cb: (data: { participantId?: string; on?: boolean; x?: number; y?: number }) => void) { onLaserCb = cb }
  function onMark(cb: (data: { enabled?: boolean; text?: string; layout?: 'br' | 'center' | 'tile' | 'diagonal' }) => void) { onMarkCb = cb }
  function onLobby(cb: (entries: LobbyEntry[]) => void) { onLobbyCb = cb }
  function onLobbyDecision(cb: (userId: number, decision: string) => void) { onLobbyDecisionCb = cb }
  function onTalkResult(cb: (result: TalkResult) => void) { onTalkResultCb = cb }
  function onChat(cb: (msg: ChatLine) => void) { onChatCb = cb }
  function onKicked(cb: (reason: string) => void) { onKickedCb = cb }
  function onReconnected(cb: () => void) { onReconnectedCb = cb }
  function onTitleChanged(cb: (payload: { title: string; byName?: string }) => void) { onTitleChangedCb = cb }
  function onTitleChangeRequest(cb: (payload: { requestId: string; requesterName: string; newTitle: string }) => void) { onTitleChangeRequestCb = cb }
  function onTitleChangeResult(cb: (payload: { approved: boolean; title: string }) => void) { onTitleChangeResultCb = cb }
  function onMemberRenamed(cb: (payload: { participantId: string; displayName: string }) => void) { onMemberRenamedCb = cb }
  function onClass(cb: (evt: ClassWsEvent) => void) { onClassCb = cb }
  function onInterviewQueue(cb: (res: InterviewQueueRes) => void) { onInterviewQueueCb = cb }

  onUnmounted(disconnect)

  return {
    connected,
    degraded,
    participants,
    invited,
    streams,
    messages,
    speakingMap,
    serverTime,
    clockDriftMs,
    connect,
    reconnectNow,
    disconnect,
    send,
    requestTalk,
    sendChat,
    onMuteAll,
    onTalk,
    onHand,
    onHands,
    onReact,
    onInk,
    onLaser,
    onMark,
    onClass,
    onLobby,
    onLobbyDecision,
    onTalkResult,
    onChat,
    onKicked,
    onReconnected,
    onTitleChanged,
    onTitleChangeRequest,
    onTitleChangeResult,
    onMemberRenamed,
    onInterviewQueue,
  }
}
