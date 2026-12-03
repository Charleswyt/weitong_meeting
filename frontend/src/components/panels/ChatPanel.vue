<template>
  <aside
    class="cp"
    :class="{ 'cp-drag': dragOver }"
    @paste="onPasteImage"
    @dragover="onDragOver"
    @dragleave.self="dragOver = false"
    @drop="onDrop"
  >
    <header class="cp-head">
      <span class="cp-title">聊天</span>
      <span class="cp-count">{{ messages.length }}</span>
      <button class="cp-icon" title="搜索" @click="searchOpen = !searchOpen"><i class="ri-search-line" /></button>
      <button class="cp-icon" @click="$emit('close')"><i class="ri-close-line" /></button>
    </header>

    <div v-if="searchOpen" class="cp-search">
      <input ref="searchRef" v-model="keyword" type="search" placeholder="搜索消息内容" />
    </div>

    <nav class="cp-tabs">
      <button
        v-for="t in tabs"
        :key="t.id"
        class="cp-tab"
        :class="{ on: tab === t.id }"
        @click="tab = t.id"
      >
        {{ t.label }}
      </button>
    </nav>

    <ul ref="listRef" class="cp-list">
      <li v-for="row in visible" :key="row.key" class="cp-row" :class="[row.kind, { mine: row.mine }]">
        <span v-if="row.kind === 'system'" class="cp-system">{{ row.text }}</span>

        <template v-else>
          <span class="cp-avatar">
            <img v-if="avatarSrcFor(row.who, row.avatar)" :src="avatarSrcFor(row.who, row.avatar)" :alt="row.who" @error="markAvatarBroken(row.who)" />
            <em v-else>{{ (row.who || '?').charAt(0) }}</em>
          </span>
          <div class="cp-bubble-wrap">
            <div class="cp-who">
              <span>{{ row.who }}</span>
              <span v-if="row.host" class="cp-tag-host">主持人</span>
              <span class="cp-time">{{ row.time }}</span>
            </div>
            <div v-if="fileOf(row.text)" class="cp-bubble cp-file">
              <i class="ri-attachment-2" />
              <a :href="assetUrl(fileOf(row.text)!.url)" :download="fileOf(row.text)!.name">{{ fileOf(row.text)!.name }}</a>
              <span>{{ fileOf(row.text)!.sizeLabel }}</span>
            </div>
            <div v-else-if="voiceOf(row.text)" class="cp-bubble cp-voice">
              <audio :src="assetUrl(voiceOf(row.text)!.url)" controls preload="none" />
              <span>{{ voiceOf(row.text)!.label }}</span>
            </div>
            <div v-else-if="isImageMsg(row.text)" class="cp-bubble cp-bubble-img">
              <span v-if="brokenImages.has(row.key)" class="cp-img-broken">
                <i class="ri-image-line" />图片已过期或无法加载
              </span>
              <img
                v-else
                :src="extractImageSrc(row.text)"
                alt="聊天图片"
                class="cp-img-thumb"
                loading="lazy"
                @load="onImageLoaded"
                @error="markImageBroken(row.key)"
                @click="previewImg = extractImageSrc(row.text)"
              />
            </div>
            <div v-else class="cp-bubble">
              <template v-for="(part, pi) in mentionParts(row.text)" :key="pi">
                <span v-if="part.mention" class="cp-at">{{ part.text }}</span>
                <template v-else>{{ part.text }}</template>
              </template>
            </div>
          </div>
        </template>
      </li>
      <li v-if="!visible.length" class="cp-empty">暂无消息</li>
    </ul>

    <div class="cp-input">
      <textarea
        ref="draftRef"
        v-model="draft"
        class="cp-textarea"
        rows="2"
        maxlength="1000"
        :placeholder="uploading ? '图片发送中…' : placeholder + '（可粘贴或拖入图片）'"
        @keydown.enter.exact.prevent="$emit('send')"
      />
      <input
        ref="imgInputRef"
        type="file"
        accept="image/png,image/jpeg,image/webp,image/gif"
        hidden
        @change="onPickImage"
      />
      <input
        ref="fileInputRef"
        type="file"
        accept=".pdf,.png,.jpg,.jpeg,.webp,.gif,.txt,.csv,.zip,.doc,.docx,.xls,.xlsx,.ppt,.pptx"
        hidden
        @change="onPickFile"
      />
      <div v-if="emojiOpen" class="cp-pop">
        <button v-for="emoji in chatEmojis" :key="emoji" type="button" @click="insertAtCursor(emoji)">{{ emoji }}</button>
      </div>
      <div v-else-if="mentionOpen" class="cp-pop cp-mention-list">
        <button type="button" @click="insertMention('所有人')">所有人</button>
        <button v-for="p in mentionTargets" :key="p.id" type="button" @click="insertMention(p.name)">{{ p.name }}</button>
        <p v-if="!mentionTargets.length" class="cp-mention-empty">还没有其他参会人，可以 @所有人</p>
      </div>
      <div class="cp-tools">
        <button
          type="button"
          class="cp-tool cp-tool-btn"
          title="发送图片"
          :disabled="uploading"
          @click="imgInputRef?.click()"
        ><i :class="uploading ? 'ri-loader-4-line cp-spin' : 'ri-image-add-line'" /></button>
        <button type="button" class="cp-tool cp-tool-btn" :class="{ on: emojiOpen }" title="表情" @click="toggleEmoji">
          <i class="ri-emotion-happy-line" />
        </button>
        <button type="button" class="cp-tool cp-tool-btn" :class="{ on: mentionOpen }" title="在消息里写上一位参会人" @click="toggleMention">
          <i class="ri-at-line" />
        </button>
        <button
          type="button"
          class="cp-tool cp-tool-btn"
          title="发送附件"
          :disabled="uploading || recording"
          @click="fileInputRef?.click()"
        ><i class="ri-attachment-2" /></button>
        <button
          type="button"
          class="cp-tool cp-tool-btn"
          :class="{ on: recording }"
          :title="recording ? '停止并发送语音' : '录一段语音'"
          :disabled="uploading"
          @click="toggleVoice"
        ><i class="ri-mic-line" /></button>
        <span v-if="recording" class="cp-rec">{{ recLabel }}</span>
        <button class="cp-send" :disabled="!draft.trim() || recording" @click="$emit('send')">发送</button>
      </div>
    </div>

    <Teleport to="body">
      <div v-if="previewImg" class="cp-lightbox" @click="previewImg = ''">
        <img :src="previewImg" alt="图片预览" @click.stop />
        <button type="button" class="cp-lightbox-close" @click="previewImg = ''">
          <i class="ri-close-line" />
        </button>
      </div>
    </Teleport>
  </aside>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import type { ChatLine } from '@/composables/useWebSocket'
import type { ParticipantVo } from '@/api/meeting'
import { avatarSrcFor, markAvatarBroken } from '@/utils/avatarImage'
import { businessClock } from '@/utils/time'
import { assetUrl } from '@/utils/request'
import { uploadChatFile, uploadChatImage } from '@/api/chat'
import { ApiError } from '@/utils/request'

const props = defineProps<{
  messages: ChatLine[]
  meetingId: number
  participants: ParticipantVo[]
  myName: string
  startedAt: string
  shareOf: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'send'): void
  (e: 'send-image', payload: string): void
  (e: 'send-file', payload: string): void
  (e: 'image-error', msg: string): void
}>()

const draft = defineModel<string>('draft', { default: '' })
const imgInputRef = ref<HTMLInputElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const previewImg = ref('')

const IMG_PREFIX = '[WT_IMG]'
const IMG_PATH_PREFIX = '/api/v1/chat/images/'
const FILE_PREFIX = '[WT_FILE]'
const VOICE_PREFIX = '[WT_VOICE]'
const FILE_URL = /^\/api\/v1\/chat\/files\/\d+$/
function isImageMsg(text: string): boolean {
  if (typeof text !== 'string' || !text.startsWith(IMG_PREFIX)) return false
  const body = text.slice(IMG_PREFIX.length)
  // 早期版本把整张图 base64 塞进正文，历史消息里还可能有，照样能显示。
  return body.startsWith(IMG_PATH_PREFIX) || body.startsWith('data:image/')
}
function extractImageSrc(text: string): string {
  const body = text.slice(IMG_PREFIX.length)
  return body.startsWith(IMG_PATH_PREFIX) ? assetUrl(body) : body
}
const brokenImages = ref<Set<string>>(new Set())
function markImageBroken(key: string) {
  brokenImages.value = new Set(brokenImages.value).add(key)
}

async function compressImageFile(file: File): Promise<Blob | null> {
  if (!file.type.startsWith('image/')) return null
  const url = URL.createObjectURL(file)
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('decode'))
      el.src = url
    })
    const maxW = 1280
    const scale = img.naturalWidth > maxW ? maxW / img.naturalWidth : 1
    const w = Math.max(1, Math.round(img.naturalWidth * scale))
    const h = Math.max(1, Math.round(img.naturalHeight * scale))
    const canvas = document.createElement('canvas')
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')
    if (!ctx) return null
    ctx.drawImage(img, 0, 0, w, h)
    const toBlob = (type: string) =>
      new Promise<Blob | null>((resolve) => canvas.toBlob((b) => resolve(b), type, 0.8))
    const webp = await toBlob('image/webp')
    // Safari 不支持编码 WebP 时会静默回落成 PNG，体积大得多，改用 JPEG。
    if (webp && webp.type === 'image/webp') return webp
    return await toBlob('image/jpeg')
  } catch {
    return null
  } finally {
    URL.revokeObjectURL(url)
  }
}

const uploading = ref(false)
async function handleImageFile(file: File) {
  if (uploading.value) return
  uploading.value = true
  try {
    const blob = await compressImageFile(file)
    if (!blob) {
      emit('image-error', '这张图片读不出来，换一张试试')
      return
    }
    const ext = blob.type === 'image/webp' ? 'webp' : 'jpg'
    const res = await uploadChatImage(props.meetingId, blob, `image.${ext}`)
    if (!res.data?.url) {
      emit('image-error', '图片上传失败，请重试')
      return
    }
    emit('send-image', `${IMG_PREFIX}${res.data.url}`)
  } catch (e) {
    console.warn('[chat] 图片上传失败', e)
  } finally {
    uploading.value = false
  }
}

async function onPickImage(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file) await handleImageFile(file)
}

function firstImageFile(data: DataTransfer | null): File | null {
  if (!data) return null
  const fromFiles = Array.from(data.files || []).find((f) => f.type.startsWith('image/'))
  if (fromFiles) return fromFiles
  const item = Array.from(data.items || []).find((i) => i.kind === 'file' && i.type.startsWith('image/'))
  return item?.getAsFile() ?? null
}

async function onPasteImage(e: ClipboardEvent) {
  const file = firstImageFile(e.clipboardData)
  if (!file) return
  e.preventDefault()
  await handleImageFile(file)
}

const dragOver = ref(false)
function onDragOver(e: DragEvent) {
  if (!Array.from(e.dataTransfer?.types || []).includes('Files')) return
  e.preventDefault()
  dragOver.value = true
}
async function onDrop(e: DragEvent) {
  dragOver.value = false
  const image = firstImageFile(e.dataTransfer)
  if (image) {
    e.preventDefault()
    await handleImageFile(image)
    return
  }
  const file = e.dataTransfer?.files?.[0]
  if (!file) return
  e.preventDefault()
  await handleAttachment(file)
}

function uploadFailText(e: unknown, what: string) {
  const status = (e as { response?: { status?: number } })?.response?.status
  if (status === 404) return `${what}接口不存在，当前会议服务还没有这一条`
  if (e instanceof ApiError && e.message) return e.message
  return `${what}上传失败，请重试`
}

function safeFileName(name: string) {
  const cleaned = name.replace(/[\t\r\n]/g, ' ').trim()
  return (cleaned || '附件').slice(0, 80)
}

async function handleAttachment(file: File) {
  if (uploading.value) return
  if (file.size > 8 * 1024 * 1024) {
    emit('image-error', '附件超过 8 MB')
    return
  }
  uploading.value = true
  try {
    const res = await uploadChatFile(props.meetingId, file, safeFileName(file.name), 'file')
    if (!res.data?.url || !FILE_URL.test(res.data.url)) {
      emit('image-error', '附件上传失败，请重试')
      return
    }
    emit('send-file', `${FILE_PREFIX}${res.data.url}\t${safeFileName(file.name)}\t${file.size}`)
  } catch (e) {
    emit('image-error', uploadFailText(e, '附件'))
  } finally {
    uploading.value = false
  }
}

async function onPickFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file) await handleAttachment(file)
}

function fileOf(text: string): { url: string; name: string; sizeLabel: string } | null {
  if (!text.startsWith(FILE_PREFIX)) return null
  const [url, name, size] = text.slice(FILE_PREFIX.length).split('\t')
  if (!url || !FILE_URL.test(url) || !name) return null
  const n = Number(size)
  return { url, name, sizeLabel: Number.isFinite(n) && n > 0 ? formatBytes(n) : '' }
}

function voiceOf(text: string): { url: string; label: string } | null {
  if (!text.startsWith(VOICE_PREFIX)) return null
  const [url, msText] = text.slice(VOICE_PREFIX.length).split('\t')
  if (!url || !FILE_URL.test(url)) return null
  const ms = Number(msText)
  const sec = Number.isFinite(ms) && ms > 0 ? Math.max(1, Math.round(ms / 1000)) : 0
  const label = sec >= 60 ? `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}` : (sec ? `${sec} 秒` : '')
  return { url, label }
}

function formatBytes(n: number) {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(n < 10 * 1024 ? 1 : 0)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

const recording = ref(false)
const recSec = ref(0)
const recLabel = computed(() => `录音 ${recSec.value} 秒，再点一次发送`)
let recorder: MediaRecorder | null = null
let recChunks: Blob[] = []
let recStream: MediaStream | null = null
let recStarted = 0
let recTimer = 0
let sendOnStop = false

function releaseRecorder() {
  window.clearInterval(recTimer)
  recTimer = 0
  recStream?.getTracks().forEach((t) => t.stop())
  recStream = null
  recorder = null
  recChunks = []
}

async function toggleVoice() {
  if (recording.value) {
    sendOnStop = true
    recording.value = false
    if (recorder?.state === 'recording') recorder.stop()
    return
  }
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
    emit('image-error', '这个浏览器不能录语音消息')
    return
  }
  let stream: MediaStream
  try {
    stream = await navigator.mediaDevices.getUserMedia({ audio: true })
  } catch {
    emit('image-error', '没有拿到麦克风，语音发不出去')
    return
  }
  const mime = MediaRecorder.isTypeSupported('audio/webm;codecs=opus')
    ? 'audio/webm;codecs=opus'
    : (MediaRecorder.isTypeSupported('audio/mp4') ? 'audio/mp4' : '')
  if (!mime) {
    stream.getTracks().forEach((t) => t.stop())
    emit('image-error', '这个浏览器不能录语音消息')
    return
  }
  recChunks = []
  recStream = stream
  recStarted = Date.now()
  recSec.value = 0
  sendOnStop = false
  recorder = new MediaRecorder(stream, { mimeType: mime })
  recorder.ondataavailable = (ev) => {
    if (ev.data.size) recChunks.push(ev.data)
  }
  recorder.onstop = () => { void finishVoice() }
  recording.value = true
  recorder.start()
  recTimer = window.setInterval(() => {
    recSec.value = Math.max(0, Math.round((Date.now() - recStarted) / 1000))
    if (recSec.value >= 60 && recorder?.state === 'recording') {
      sendOnStop = true
      recording.value = false
      recorder.stop()
    }
  }, 250)
}

async function finishVoice() {
  const blob = new Blob(recChunks, { type: recorder?.mimeType || 'audio/webm' })
  const ms = Date.now() - recStarted
  const send = sendOnStop
  releaseRecorder()
  recording.value = false
  if (!send || ms < 400 || blob.size < 200) {
    if (send) emit('image-error', '录音太短')
    return
  }
  uploading.value = true
  try {
    const ext = blob.type.includes('mp4') ? 'm4a' : 'webm'
    const res = await uploadChatFile(props.meetingId, blob, `voice.${ext}`, 'voice')
    if (!res.data?.url || !FILE_URL.test(res.data.url)) {
      emit('image-error', '语音上传失败，请重试')
      return
    }
    emit('send-file', `${VOICE_PREFIX}${res.data.url}\t${ms}`)
  } catch (e) {
    emit('image-error', uploadFailText(e, '语音'))
  } finally {
    uploading.value = false
  }
}

onUnmounted(() => {
  sendOnStop = false
  if (recorder && recorder.state !== 'inactive') recorder.stop()
  else releaseRecorder()
})

type Tab = 'all' | 'host' | 'mine'
const tabs: Array<{ id: Tab; label: string }> = [
  { id: 'all', label: '全部' },
  { id: 'host', label: '主持人' },
  { id: 'mine', label: '仅我' },
]
const tab = ref<Tab>('all')
const searchOpen = ref(false)
const keyword = ref('')
const listRef = ref<HTMLElement | null>(null)
const searchRef = ref<HTMLTextAreaElement | null>(null)

const chatEmojis = ['😀', '😄', '😉', '😂', '👍', '👏', '🙏', '❤️', '🎉', '👋', '✅', '🔥']
const emojiOpen = ref(false)
const mentionOpen = ref(false)
const draftRef = ref<HTMLTextAreaElement | null>(null)

const mentionTargets = computed(() => props.participants.filter((p) => p.name && p.name !== props.myName))

function toggleEmoji() {
  emojiOpen.value = !emojiOpen.value
  mentionOpen.value = false
}
function toggleMention() {
  mentionOpen.value = !mentionOpen.value
  emojiOpen.value = false
}

function insertAtCursor(text: string) {
  const el = draftRef.value
  const cur = draft.value
  const start = el?.selectionStart ?? cur.length
  const end = el?.selectionEnd ?? cur.length
  const next = cur.slice(0, start) + text + cur.slice(end)
  if (next.length > 1000) return
  draft.value = next
  const pos = start + text.length
  void nextTick(() => {
    el?.focus()
    el?.setSelectionRange(pos, pos)
  })
}

function insertMention(name: string) {
  insertAtCursor(`@${name} `)
  mentionOpen.value = false
}

function mentionParts(text: string): Array<{ text: string; mention: boolean }> {
  const names = [...new Set([...props.participants.map((p) => p.name).filter(Boolean), '所有人'])]
    .sort((a, b) => b.length - a.length)
  const parts: Array<{ text: string; mention: boolean }> = []
  let i = 0
  while (i < text.length) {
    if (text[i] === '@') {
      const hit = names.find((n) => text.startsWith(n, i + 1))
      const end = hit ? i + 1 + hit.length : -1
      const boundary = end >= 0 ? text[end] : ''
      if (hit && (boundary === undefined || boundary === '' || /[\s，。！？、,.!?]/.test(boundary))) {
        parts.push({ text: '@' + hit, mention: true })
        i = end
        continue
      }
    }
    const nextAt = text.indexOf('@', i + 1)
    const end = nextAt === -1 ? text.length : nextAt
    parts.push({ text: text.slice(i, end), mention: false })
    i = end
  }
  return parts
}

const hostNames = computed(() => new Set(props.participants.filter((p) => p.isHost).map((p) => p.name)))

function hhmm(iso: string) {
  if (!iso) return ''
  return businessClock(iso)
}

interface Row {
  key: string
  kind: 'msg' | 'system'
  who: string
  text: string
  time: string
  mine: boolean
  host: boolean
  avatar: string
  at: number
}

// 系统行只由真实状态派生：开会时刻、当前共享者。不编造事件。
const systemRows = computed<Row[]>(() => {
  const out: Row[] = []
  if (props.startedAt) {
    out.push({
      key: 'sys-start', kind: 'system', who: '', text: `会议已开始 · ${hhmm(props.startedAt)}`,
      time: '', mine: false, host: false, avatar: '', at: new Date(props.startedAt).getTime(),
    })
  }
  if (props.shareOf) {
    out.push({
      key: 'sys-share', kind: 'system', who: '', text: `${props.shareOf} 正在共享屏幕`,
      time: '', mine: false, host: false, avatar: '', at: Number.MAX_SAFE_INTEGER,
    })
  }
  return out
})

const messageRows = computed<Row[]>(() =>
  props.messages.map((m, i) => ({
    key: 'm-' + (m.id ?? i),
    kind: 'msg' as const,
    who: m.senderName || '参会者',
    text: m.text,
    time: hhmm(m.sentAt),
    mine: !!m.senderName && m.senderName === props.myName,
    host: hostNames.value.has(m.senderName || ''),
    avatar: props.participants.find((p) => p.name === m.senderName)?.avatar || '',
    at: new Date(m.sentAt).getTime() || 0,
  })),
)

const visible = computed<Row[]>(() => {
  const kw = keyword.value.trim().toLowerCase()
  let rows: Row[] = [...systemRows.value, ...messageRows.value]
  if (tab.value === 'host') rows = rows.filter((r) => r.kind === 'msg' && r.host)
  if (tab.value === 'mine') rows = rows.filter((r) => r.kind === 'msg' && r.mine)
  if (kw) rows = rows.filter((r) => r.text.toLowerCase().includes(kw))
  return rows.sort((a, b) => a.at - b.at)
})

const placeholder = computed(() =>
  tab.value === 'mine' ? '发送消息给自己' : '发送消息给所有人',
)

function scrollToBottom() {
  if (listRef.value) listRef.value.scrollTop = listRef.value.scrollHeight
}
watch(
  () => visible.value.length,
  async () => {
    await nextTick()
    scrollToBottom()
  },
)
// 图片加载完才有高度：只在用户本来就停在底部附近时跟随，避免把翻看历史的人拽回去。
function onImageLoaded() {
  const el = listRef.value
  if (el && el.scrollHeight - el.scrollTop - el.clientHeight < 240) scrollToBottom()
}

watch(searchOpen, async (v) => {
  if (v) {
    await nextTick()
    searchRef.value?.focus()
  }
})
</script>

<style scoped>
.cp {
  width: 288px; flex-shrink: 0; display: flex; flex-direction: column;
  background: var(--bg-card); border-left: 1px solid var(--border-soft);
}
.cp-head {
  display: flex; align-items: center; gap: 6px; height: 46px; padding: 0 14px;
  border-bottom: 1px solid var(--border-soft);
}
.cp-title { font-size: 14px; font-weight: 600; color: var(--text-primary); }
.cp-count {
  min-width: 20px; padding: 0 6px; height: 18px; line-height: 18px; border-radius: var(--radius-pill);
  background: var(--bg-hover); font-size: 12px; color: var(--text-tertiary); text-align: center;
}
.cp-icon {
  margin-left: auto; width: 24px; height: 24px; border: 0; background: transparent;
  color: var(--text-muted); cursor: pointer; font-size: 13px; border-radius: 6px;
}
.cp-icon + .cp-icon { margin-left: 0; }
.cp-icon:hover { background: var(--bg-hover); color: var(--text-primary); }

.cp-search { padding: 10px 14px 0; }
.cp-search input {
  width: 100%; height: 32px; padding: 0 12px; font-size: 13px; outline: none;
  background: var(--bg-input); border: 1px solid var(--border-color); border-radius: var(--radius);
  color: var(--text-primary);
}
.cp-search input:focus { border-color: var(--primary); }

.cp-tabs { display: flex; gap: 16px; padding: 10px 14px 0; border-bottom: 1px solid var(--border-soft); }
.cp-tab {
  position: relative; padding: 0 0 9px; border: 0; background: transparent; cursor: pointer;
  font-size: 13px; color: var(--text-tertiary);
}
.cp-tab.on { color: var(--primary-text); font-weight: 500; }
.cp-tab.on::after {
  content: ''; position: absolute; left: 0; right: 0; bottom: 0; height: 2px;
  background: var(--primary); border-radius: 2px;
}

.cp-list { flex: 1; margin: 0; padding: 12px; list-style: none; overflow-y: auto; }
.cp-row + .cp-row { margin-top: 12px; }
.cp-row.system { display: flex; justify-content: center; }
.cp-system { font-size: 11px; color: var(--text-muted); }
.cp-row.mine { flex-direction: row-reverse; }
.cp-avatar {
  width: 28px; height: 28px; border-radius: 50%; overflow: hidden; flex-shrink: 0;
  background: var(--primary-soft); display: flex; align-items: center; justify-content: center;
}
.cp-avatar img { width: 100%; height: 100%; object-fit: cover; }
.cp-avatar em { font-style: normal; font-size: 12px; font-weight: 600; color: var(--primary-text); }
.cp-bubble-wrap { margin-left: 8px; max-width: 210px; }
.cp-row.mine .cp-bubble-wrap { margin-left: 0; margin-right: 8px; }
.cp-who { display: flex; align-items: center; gap: 5px; font-size: 11px; color: var(--text-muted); }
.cp-row.mine .cp-who { flex-direction: row-reverse; }
.cp-tag-host { padding: 0 4px; border-radius: 4px; background: var(--primary-soft); color: var(--primary-text); }
.cp-bubble {
  margin-top: 4px; padding: 8px 10px; font-size: 13px; line-height: 1.5; word-break: break-word;
  background: var(--bg-hover); color: var(--text-secondary);
  border-radius: 4px 11px 11px 11px;
}
.cp-row.mine .cp-bubble {
  background: var(--primary); color: #fff; border-radius: 11px 4px 11px 11px;
}
.cp-bubble-img,
.cp-file,
.cp-voice {
  padding: 4px !important;
  background: var(--bg-card) !important;
  color: var(--text-primary) !important;
  border: 1px solid var(--border-soft);
}
.cp-file {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px !important;
}
.cp-file a { color: var(--primary-text); text-decoration: none; word-break: break-all; }
.cp-file span, .cp-voice span { font-size: 11px; color: var(--text-muted); }
.cp-voice { display: flex; flex-direction: column; gap: 4px; padding: 8px !important; }
.cp-voice audio { width: 180px; height: 32px; }
.cp-rec { font-size: 12px; color: #b45309; white-space: nowrap; }
.cp-img-thumb {
  display: block;
  max-width: 196px;
  max-height: 180px;
  border-radius: 8px;
  object-fit: cover;
  cursor: zoom-in;
}
.cp-tool.cp-tool-btn {
  border: none;
  background: transparent;
  padding: 0;
  cursor: pointer;
  opacity: 1;
  color: var(--text-secondary);
}
.cp-tool.cp-tool-btn:hover,
.cp-tool.cp-tool-btn.on { color: var(--primary-text); }
.cp-tool.cp-tool-btn:disabled { cursor: progress; }
.cp-spin { display: inline-block; animation: cp-spin 0.9s linear infinite; }
@keyframes cp-spin { to { transform: rotate(360deg); } }
.cp-img-broken {
  display: inline-flex; align-items: center; gap: 4px; padding: 6px 8px;
  font-size: 12px; color: var(--text-muted);
}
.cp-drag { outline: 2px dashed var(--primary); outline-offset: -4px; }
.cp-lightbox {
  position: fixed;
  inset: 0;
  z-index: 3200;
  background: rgba(2, 6, 23, 0.82);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}
.cp-lightbox img {
  max-width: 92vw;
  max-height: 88vh;
  border-radius: 12px;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
}
.cp-lightbox-close {
  position: fixed;
  top: 20px;
  right: 24px;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background: rgba(15, 23, 42, 0.72);
  color: #fff;
  font-size: 20px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.cp-empty { font-size: 12px; color: var(--text-muted); text-align: center; padding: 20px 0; }

.cp-input { position: relative; border-top: 1px solid var(--border-soft); padding: 10px 12px; }
.cp-pop {
  position: absolute;
  left: 12px;
  right: 12px;
  bottom: calc(100% - 6px);
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 8px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.12);
  z-index: 4;
}
.cp-pop button {
  border: 0;
  background: transparent;
  min-width: 32px;
  height: 32px;
  border-radius: 8px;
  cursor: pointer;
  color: var(--text-primary);
  font-size: 18px;
}
.cp-pop button:hover { background: var(--bg-hover); }
.cp-mention-list { flex-direction: column; flex-wrap: nowrap; max-height: 180px; overflow: auto; }
.cp-mention-list button { width: 100%; text-align: left; font-size: 13px; padding: 0 8px; }
.cp-mention-empty { margin: 0; padding: 4px 8px; font-size: 12px; color: var(--text-muted); }
.cp-at { color: var(--primary-text); font-weight: 600; }
.cp-textarea {
  width: 100%; resize: none; border: 1px solid var(--border-color); border-radius: var(--radius);
  background: var(--bg-input); padding: 8px 10px; font-size: 13px; line-height: 1.5; outline: none;
  color: var(--text-primary); font-family: inherit;
}
.cp-textarea:focus { border-color: var(--primary); }
.cp-tools { display: flex; align-items: center; gap: 8px; margin-top: 8px; }
.cp-tool { font-size: 14px; color: var(--text-muted); cursor: not-allowed; opacity: 0.6; }
.cp-tool:hover { color: var(--text-secondary); }
.cp-send {
  margin-left: auto; height: 28px; padding: 0 14px; border: 0; border-radius: var(--radius);
  background: var(--primary); color: #fff; font-size: 13px; cursor: pointer;
}
.cp-send:disabled { background: var(--border-color); color: var(--text-muted); cursor: not-allowed; }

@media (max-width: 767px) {
  .cp { width: 100%; }
  .cp-bubble-wrap { max-width: min(78vw, 280px); }
}
</style>
