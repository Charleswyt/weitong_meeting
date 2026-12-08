// 语音对讲中的「决议 / 待办」实时识别。
//
// 输入是一句一句的转写（说话人 + 文本），输出是带「责任人 / 事项 / 时限」的条目。
// 纯规则实现，不依赖网络，也不依赖会后纪要：对讲还没结束就能一条条冒出来，等人确认。
//
// 和 components/meeting/meetingFollowups.ts（从会后纪要正文里扫）是两套入口，但口径一致：
// 责任人 / 时限识别不出来就写「未注明」，不编造。这里多做的是对话特有的几件事：
//   · 「你」「我」要按说话人折算成真人（两个人对讲时「你」就是对方）；
//   · 「这个我来」「好的我负责」是应答，要把责任人补到上一条还没人认领的待办上；
//   · 「周五前吧」是对上一条待办补时限；
//   · 「明天」「周五」顺手换算成具体日期，免得会后没人记得是哪天。

export type FollowupKind = 'resolution' | 'todo'

export interface LiveCaption {
  id: string | number
  speaker: string
  text: string
  /** 毫秒时间戳 */
  at: number
}

export interface TrackerContext {
  /** 本端用户的显示名 */
  self: string
  /** 通话里所有人的显示名（含本端） */
  names: string[]
}

export interface LiveFollowup {
  id: string
  kind: FollowupKind
  owner: string
  matter: string
  due: string
  /** 说这句话的人 */
  speaker: string
  /** 原话，供核对 */
  source: string
  at: number
  /** 责任人怎么来的：原话点名 / 说话人自己认领 / 对方应答认领 / 「你」折算 / 没识别到 */
  ownerFrom: 'named' | 'speaker' | 'accepted' | 'addressee' | 'unknown'
}

export const UNSET = '未注明'

// ---------------------------------------------------------------------------------------------
// 词表
// ---------------------------------------------------------------------------------------------

const ACTION =
  '负责|跟进|落实|完成|处理|提交|整理|确认|准备|安排|协调|修复|联系|更新|发送|发给|汇总|补充|核实|修改|调整|完善|梳理|测试|联调|申请|上报|汇报|对接|排查|安装|部署|升级|反馈|回复|通知|预约|采购|输出|出一版|给我|发我|写一下|做一下|看一下|查一下|发一下|报一下|跑一遍|回传|同步|盯一下|盯着|搞定|解决'
const ACTION_RE = new RegExp(`(?:${ACTION})`)

const OBLIGATION_RE =
  /需要|要|得|必须|记得|别忘|务必|请|麻烦|让|由|负责|跟进|落实|我来|我会|我去|我这边|我先|我将|我就|待办|任务|行动项|安排|交给|拜托|帮我|帮忙|你(?:把|来|去|先|最好|这边)/

const RESOLUTION_RE =
  /决定|决议|一致同意|达成一致|拍板|敲定|就这么定|就这样定|定下来|确认采用|结论是|结论[:：]|通过了?(?:该|这|此|上述)?(?:方案|提案|议案|事项)|批准|同意(?:采用|按|使用|执行|启用|方案)/

const NEGATION_RE = /不用|不需要|无需|不必|不要再|不用再|别再/
const HYPOTHESIS_RE = /^(?:如果|假如|要是|万一|假设)/
const QUESTION_RE = /[？?]\s*$|(?:吗|呢|么)[，,。！!\s]*$|是不是|有没有|能不能|可不可以|要不要|行不行/
const REQUEST_RE = /请|麻烦|拜托|能不能请|可以请|帮我|帮忙/
// 过去时：「已经提交了」「整理完了」是在汇报，不是在派活。
const PAST_RE = /(?:已经|已|刚才|刚刚|昨天|上次).{0,8}(?:完成|提交|确认|处理|整理|发送|发给|更新|修复|联系|测试)|(?:完成|提交|处理|整理|修复|更新|发送)了(?![，,]?(?:再|然后|接着))/
// 单字语气词必须后面跟停顿才剥，否则会把「对接」剥成「接」
const LEADING_FILLER_RE =
  /^(?:(?:好的?|行|可以|嗯+|呃+|哦+|噢+|对了?|OK|ok|那么?)(?:[，,、\s:：]+|$)|(?:然后|所以|就是|这样|另外|还有|其次|最后|首先|那就|那我们|总之|综上|第[一二三四五六七八九十])[，,、\s:：]*)/i
const ACCEPT_RE =
  /^(?:好的?|行|可以|没问题|收到|明白|了解|OK|ok|嗯+|哦+)?[，,、\s]*(?:这个|这件事|这事|这块|那个|这活儿?)?(?:就)?(?:我|咱们|我们|这边)?(?:来|会|去|这边)?(?:负责|跟进|处理|落实|搞定|安排|弄|做|办)(?:吧|了|就好|就行)?[。！!\s]*$|^(?:好的?|行|可以|没问题|收到|明白|了解|OK|ok|嗯+)?[，,、\s]*(?:这个|这件事|这事|这块|那个)?(?:我|这边)(?:来|会|去|负责|跟进|处理|搞定|安排)(?:吧|了|就好|就行)?[。！!\s]*$/
const ACK_ONLY_RE = /^(?:好的?|行|可以|没问题|收到|明白|了解|OK|ok|嗯+|哦+)[，,。！!\s]*(?:收到|明白|了解)?[。！!\s]*$/

// 不会是人名的常见词，避免「平台负责」「系统跟进」被当成责任人
const OWNER_STOP = new Set([
  '建议', '平台', '系统', '报告', '专家', '我们', '项目', '这个', '可以', '需要', '进行', '没有', '目前', '整个',
  '是否', '还是', '以及', '通过', '对于', '关于', '如果', '现在', '具体', '相关', '其中', '已经', '不要', '最好',
  '希望', '能够', '一个', '什么', '怎么', '用户', '团队', '合同', '成果', '模型', '场景', '数据', '网络', '边缘',
  '云端', '会议', '大家', '各位', '谁', '有人', '别人', '对方', '双方', '你们', '他们', '我方', '贵方', '这边',
  '那边', '后续', '随后', '稍后', '回头', '回去', '之后', '然后', '同时', '另外', '其他', '其它',
])

const DIGIT = '[0-9]{1,2}|[一二两三四五六七八九十]{1,3}'
const WEEK = '(?:本|这|下|下下)?(?:周|星期|礼拜)[一二三四五六日天]'
const DAY_PART = new RegExp(
  `(?:\\d{4}年)?\\d{1,2}月\\d{1,2}[日号]|(?:\\d{1,2}月)?(?:${DIGIT})[号日]|${WEEK}|今天|今晚|今早|明天|明早|明晚|后天|大后天|本周|这周|下周|本月|下个?月|月底|月末|年底|周末|会后|会议结束后|会议后`,
)
const TIME_PART = new RegExp(
  `(?:上午|中午|下午|晚上|早上|傍晚|凌晨)?(?:(?:${DIGIT})[点时](?:半|(?:${DIGIT})分?)?|下班|午休|开会|开会前)`,
)
const TAIL_PART = /(?:之前|以前|前|之内|以内|内|底前|结束前|前后|左右|之后|以后|后)/
const RELATIVE_RE = new RegExp(`(?:${DIGIT})\\s*个?\\s*(?:小时|分钟|天|周|月|工作日)(?:之内|以内|内|之后|后)`)
const URGENT_RE = /尽快|尽早|马上|立刻|立即|越快越好|当天|今天内|本周内|这周内|下周内|本月内|月内|周内/

// ---------------------------------------------------------------------------------------------
// 时间
// ---------------------------------------------------------------------------------------------

/** 业务时区（东八区）的「今天」，返回 UTC 零点表示的日期毫秒，便于纯日历运算。 */
function businessToday(now: number): number {
  const d = new Date(now + 8 * 3600_000)
  return Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate())
}

const WEEKDAY_NAME = ['日', '一', '二', '三', '四', '五', '六']
function fmtDate(ms: number): string {
  const d = new Date(ms)
  return `${d.getUTCMonth() + 1}月${d.getUTCDate()}日 周${WEEKDAY_NAME[d.getUTCDay()]}`
}

/** 把「明天」「周五」「下周一」「月底」换算成具体日期；认不出来返回空串。 */
function resolveDay(phrase: string, now = Date.now()): string {
  const today = businessToday(now)
  const DAY = 86_400_000
  const dow = new Date(today).getUTCDay() // 0=日
  const monOffset = (dow + 6) % 7 // 本周一距今天
  const monday = today - monOffset * DAY
  let m: RegExpExecArray | null
  if (/大后天/.test(phrase)) return fmtDate(today + 3 * DAY)
  if (/后天/.test(phrase)) return fmtDate(today + 2 * DAY)
  if (/明天|明早|明晚/.test(phrase)) return fmtDate(today + DAY)
  if (/今天|今晚|今早/.test(phrase)) return fmtDate(today)
  if ((m = /(下下|下|本|这)?(?:周|星期|礼拜)([一二三四五六日天])/.exec(phrase))) {
    const target = '一二三四五六日天'.indexOf(m[2])
    const idx = target === 7 ? 6 : target // 日/天 → 周日 = 本周第 7 天
    let week = monday
    if (m[1] === '下') week += 7 * DAY
    else if (m[1] === '下下') week += 14 * DAY
    let at = week + idx * DAY
    // 光说「周五」：指最近的那个周五（今天就是周五则算今天）
    if (!m[1] && at < today) at += 7 * DAY
    return fmtDate(at)
  }
  if (/月底|月末/.test(phrase)) {
    const d = new Date(today)
    const last = Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)
    return fmtDate(last)
  }
  if ((m = /(?:(\d{4})年)?(\d{1,2})月(\d{1,2})[日号]/.exec(phrase))) {
    const y = m[1] ? Number(m[1]) : new Date(today).getUTCFullYear()
    let at = Date.UTC(y, Number(m[2]) - 1, Number(m[3]))
    if (!m[1] && at < today - 30 * DAY) at = Date.UTC(y + 1, Number(m[2]) - 1, Number(m[3]))
    return fmtDate(at)
  }
  return ''
}

/** 从一句话里抽时限。返回 { text: 说话原样, phrase: 在原句中的片段 }；没有则 null。 */
function findDue(sentence: string): { text: string; phrase: string } | null {
  const s = sentence
  const rel = RELATIVE_RE.exec(s)
  if (rel) return { text: rel[0].replace(/\s+/g, ''), phrase: rel[0] }
  const day = DAY_PART.exec(s)
  const timeRe = new RegExp(TIME_PART.source, 'g')
  // 时间点要紧挨在日期后面（允许中间一个「的」），否则「下班」之类会误挂
  let time: RegExpExecArray | null = null
  if (day) {
    const rest = s.slice(day.index + day[0].length)
    const t = new RegExp('^的?\\s*(' + TIME_PART.source + ')').exec(rest)
    if (t) time = Object.assign([t[1]], { index: day.index + day[0].length + (t[0].length - t[1].length) }) as unknown as RegExpExecArray
  } else {
    timeRe.lastIndex = 0
    time = timeRe.exec(s)
    // 光有「下班」没有「前」不算时限（可能是别的上下文）
    if (time) {
      const after = s.slice(time.index + time[0].length)
      if (!TAIL_PART.test(after.slice(0, 3))) time = null
    }
  }
  if (day || time) {
    const start = day ? day.index : (time as RegExpExecArray).index
    let end = day ? day.index + day[0].length : (time as RegExpExecArray).index + (time as RegExpExecArray)[0].length
    if (day && time) end = time.index + time[0].length
    const tail = TAIL_PART.exec(s.slice(end, end + 4))
    if (tail && tail.index === 0) end += tail[0].length
    const phrase = s.slice(start, end)
    return { text: phrase.replace(/\s+/g, ''), phrase }
  }
  const urgent = URGENT_RE.exec(s)
  if (urgent) return { text: urgent[0], phrase: urgent[0] }
  return null
}

function dueLabel(found: { text: string; phrase: string } | null, now: number): string {
  if (!found) return UNSET
  const date = resolveDay(found.text, now)
  return date ? `${found.text}（${date}）` : found.text
}

// ---------------------------------------------------------------------------------------------
// 人名
// ---------------------------------------------------------------------------------------------

function cleanOwner(name: string): string {
  const v = (name || '').trim()
  if (!v || OWNER_STOP.has(v) || v.length > 12) return ''
  // 代词开头、或夹着动词虚词的，都不是人名（「这个我」「提交上」）
  if (/^(?:这|那|我|你|他|她|它|咱|各|某|每|其)/.test(v) || /[来去把的了在上下]/.test(v)) return ''
  return v
}

interface PersonHit {
  name: string
  index: number
  end: number
}

/** 在句子里找通话成员（支持「老张」「小李」「张总」这类称呼）。 */
/** 说话人当责任人：通话成员名直接用（含「对方」这类兜底称呼），其余走人名清洗。 */
function personName(n: string, ctx: TrackerContext): string {
  const v = (n || '').trim()
  if (v && ctx.names.includes(v)) return v
  return cleanOwner(v)
}

function findPeople(text: string, names: string[]): PersonHit[] {
  const hits: PersonHit[] = []
  for (const raw of names) {
    const name = (raw || '').trim()
    if (!name || name === '我') continue
    const variants = [name]
    if (name.length >= 2 && name.length <= 4 && /^[\u4e00-\u9fa5]+$/.test(name)) {
      const sur = name[0]
      variants.push(`老${sur}`, `小${sur}`, `${sur}总`, `${sur}工`, `${sur}老师`, `${sur}经理`, `${sur}主任`, `${sur}博士`)
      if (name.length >= 3) variants.push(name.slice(1)) // 「王强」→「强」太短不收，三字名收后两字
    }
    for (const v of variants) {
      if (v.length < 2) continue
      const at = text.indexOf(v)
      if (at >= 0) hits.push({ name, index: at, end: at + v.length })
    }
  }
  return hits.sort((a, b) => a.index - b.index)
}

// ---------------------------------------------------------------------------------------------
// 句子处理
// ---------------------------------------------------------------------------------------------

function splitSentences(text: string): string[] {
  const parts = text
    .replace(/\s+/g, ' ')
    .split(/(?<=[。！!？?；;\n])/)
    .map((s) => s.trim())
    .filter(Boolean)
  const out: string[] = []
  for (const part of parts) {
    // 语音转写常常没有标点：按明显的话题转折再切一刀
    const pieces = part.split(/(?=(?:另外|还有一点|还有一件|其次|第二[，,点件]|第三[，,点件]|最后一[点件]))/)
    for (const p of pieces) if (p.trim()) out.push(p.trim())
  }
  return out
}

function stripLeading(sentence: string): string {
  let s = sentence.trim()
  for (let i = 0; i < 4; i++) {
    const next = s.replace(LEADING_FILLER_RE, '')
    if (next === s) break
    s = next
  }
  return s
}

function hashId(kind: string, matter: string): string {
  let h = 0
  const s = kind + '\n' + matter.replace(/[\s，,。.、；;：:！!？?]/g, '')
  for (let i = 0; i < s.length; i++) h = Math.imul(h, 31) + s.charCodeAt(i)
  return 'lv' + (h >>> 0).toString(36)
}

function escapeRe(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function tidy(s: string): string {
  return s
    .replace(/[，,、]{2,}/g, '，')
    .replace(/^[，,、:：。！!？?；;\s]+|[，,、:：。！!？?；;\s]+$/g, '')
    .trim()
}

interface Parsed {
  kind: FollowupKind
  owner: string
  ownerFrom: LiveFollowup['ownerFrom']
  matter: string
  due: string
}

/** 把「你 / 我」折算成真人：两个人对讲时，「你」就是对方。 */
function pronounOwner(
  sentence: string,
  speaker: string,
  ctx: TrackerContext,
): { owner: string; from: LiveFollowup['ownerFrom'] } | null {
  const others = ctx.names.filter((n) => n && n !== speaker)
  if (/(?:^|[，,、\s])我(?:来|会|去|这边|先|负责|马上|尽快|将|就|再|得|要|需要|可以|帮你|帮忙)|^我(?!们)/.test(sentence)) {
    const who = personName(speaker, ctx)
    if (who) return { owner: who, from: 'speaker' }
  }
  if (/(?:^|[，,、\s])你(?!们)(?:来|去|这边|负责|先|最好|需要|要|得|记得|帮我|帮忙|把|跟进|整理|准备|提交|确认|处理|安排|联系|更新)/.test(sentence)) {
    if (others.length === 1) return { owner: others[0], from: 'addressee' }
  }
  return null
}

function parseSentence(raw: string, speaker: string, ctx: TrackerContext, now: number): Parsed | null {
  const original = raw.trim()
  let s = stripLeading(original)
  if (s.replace(/[，,。！!？?；;\s]/g, '').length < 6) return null
  if (HYPOTHESIS_RE.test(s)) return null

  const isQuestion = QUESTION_RE.test(s)
  const dueFound = findDue(s)
  const people = findPeople(s, ctx.names)

  // ---- 决议 ----
  if (RESOLUTION_RE.test(s) && !isQuestion) {
    let matter = s.replace(
      /^(?:经过(?:讨论|研究|商量|评估|沟通)[，,]?)?(?:会议|我们|大家|双方|本次会议|今天)?(?:一致)?(?:决定|决议|同意|确认|达成一致|通过了?|批准|拍板|敲定|就这么定|定下来|结论是|结论)[：:，,\s]*/, '',
    )
    if (matter === s) matter = s
    const withoutDue = dueFound ? tidy(matter.replace(new RegExp(escapeRe(dueFound.phrase)), '')) : matter
    matter = tidy(withoutDue.length >= 6 ? withoutDue : matter)
    if (matter.length < 4) return null
    const owner = people.length && /负责|牵头|主导/.test(s) ? people[0].name : ''
    return {
      kind: 'resolution',
      owner: owner || UNSET,
      ownerFrom: owner ? 'named' : 'unknown',
      matter,
      due: dueLabel(dueFound, now),
    }
  }

  // ---- 待办 ----
  if (isQuestion && !(REQUEST_RE.test(s) && ACTION_RE.test(s) && (dueFound || people.length))) return null
  if (NEGATION_RE.test(s)) return null
  if (!ACTION_RE.test(s) || !OBLIGATION_RE.test(s)) return null
  if (PAST_RE.test(s) && !/(?:接下来|然后|再|后续|还要|还需要|还得|需要|要)/.test(s)) return null

  // 责任人：点名 > 「由/请 X」> 「X + 动作」> 你/我
  let owner = ''
  let from: LiveFollowup['ownerFrom'] = 'unknown'
  const named = people.find((p) => {
    const before = s.slice(Math.max(0, p.index - 3), p.index)
    const after = s.slice(p.end, p.end + 8)
    return /(?<![申邀聘敬恳])请|麻烦|让|由|叫|交给|安排|拜托|找/.test(before) || new RegExp(`^(?:你|来|去|要|需要|负责|会|将|得|先|能|可以)?(?:${ACTION})`).test(after)
  })
  if (named) {
    owner = named.name
    from = 'named'
  } else {
    const byRe = /(?:由|(?<![申邀聘敬恳])请|麻烦|让|交给|拜托)([\u4e00-\u9fa5A-Za-z0-9]{2,4})(?=负责|跟进|落实|完成|处理|来|去|把|于|在|周|[0-9])/.exec(s)
    const plain = /([\u4e00-\u9fa5]{2,3})(?:来)?负责/.exec(s)
    const hit = cleanOwner(byRe?.[1] || '') || cleanOwner(plain?.[1] || '')
    if (hit) {
      owner = hit
      from = 'named'
    }
  }
  if (!owner) {
    const p = pronounOwner(s, speaker, ctx)
    if (p) {
      owner = p.owner
      from = p.from
    }
  }

  // 光有动词没有人、也没有时限：多半只是随口一说，不收（宁缺毋滥）
  if (!owner && !dueFound && !/待办|任务|行动项|需要有人|得有人|要有人/.test(s)) return null

  // 事项：去掉时限和「请X负责 / 我来」这类开头，留下要做的事
  let matter = s
  if (dueFound) {
    matter = matter.replace(new RegExp(`在?${escapeRe(dueFound.phrase)}(?:完成|做完|搞定|给我|发我|发给我|提交|交付|给到我)?`), '')
  }
  if (owner) {
    const o = escapeRe(owner)
    matter = matter.replace(new RegExp(`^(?:请|麻烦|让|由|叫|拜托|交给)?\\s*(?:老|小)?${o}(?:总|工|老师|经理|主任|博士)?(?:你)?(?:来|去)?(?:负责|跟进)?[，,]?`), '')
  }
  matter = matter
    .replace(/^(?:请|麻烦)?你(?:来|去|这边|先|最好|需要|要|得|记得)?(?:负责|跟进)?[，,]?/, '')
    .replace(/^(?:请|麻烦)?我(?:来|会|去|这边|先|负责|马上|尽快|将|就|再|得|要|需要)?(?:负责|跟进)?[，,]?/, '')
  matter = tidy(matter)
  if (matter.length < 4) matter = tidy(s)
  if (matter.length < 4) return null
  if (matter.length > 80) matter = matter.slice(0, 80) + '…'

  return { kind: 'todo', owner: owner || UNSET, ownerFrom: from, matter, due: dueLabel(dueFound, now) }
}

// ---------------------------------------------------------------------------------------------
// 跟踪器：一句一句喂，边聊边出条目
// ---------------------------------------------------------------------------------------------

export class FollowupTracker {
  items: LiveFollowup[] = []
  private seenLines = new Set<string>()
  private ctx: () => TrackerContext
  /** 应答 / 补时限最多回溯多久（毫秒） */
  private readonly linkWindowMs = 90_000

  constructor(ctx: () => TrackerContext) {
    this.ctx = ctx
  }

  /** 喂一句转写；返回这一句造成变化（新增或补全）的条目。 */
  feed(line: LiveCaption): LiveFollowup[] {
    const key = String(line.id)
    const text = (line.text || '').trim()
    if (!text) return []
    // 转写会对同一句话反复修订：同 id 同文本不重复处理
    const sig = key + '\u0000' + text
    if (this.seenLines.has(sig)) return []
    this.seenLines.add(sig)

    const ctx = this.ctx()
    const speaker = (line.speaker || '').trim()
    const now = Date.now()
    const changed: LiveFollowup[] = []
    const touch = (it: LiveFollowup) => {
      if (!changed.includes(it)) changed.push(it)
    }

    for (const sentence of splitSentences(text)) {
      const plain = stripLeading(sentence)

      // 1) 应答：「好的，我来」「这个我负责」→ 认领上一条还没人负责的待办
      if (ACCEPT_RE.test(plain) || ACCEPT_RE.test(sentence)) {
        const target = this.lastOpenTodo(line.at, (it) => it.owner === UNSET)
        const who = personName(speaker, ctx)
        if (target && who) {
          target.owner = who
          target.ownerFrom = 'accepted'
          touch(target)
        }
        // 纯应答（「这个我来负责」）本身不是一条待办：没有可认领的就丢掉，别当新事项
        if (target || /^(?:好的?|行|可以|没问题|收到|明白|了解|OK|ok|嗯+|哦+)?[，,、\s]*(?:这个|这件事|这事|这块|那个)?(?:我|这边)?(?:来|会|去)?(?:负责|跟进|处理|搞定)(?:吧|了|就好|就行)?[。！!\s]*$/.test(plain)) continue
      }
      // 纯「好的 / 收到」：不产生新条目，也不报错
      if (ACK_ONLY_RE.test(sentence)) continue

      const parsed = parseSentence(sentence, speaker, ctx, now)

      // 2) 补时限：「周五前吧」「下周一前给我」（句子很短、上一条还没时限）
      if (!parsed || (parsed.kind === 'todo' && parsed.matter.length <= 8 && parsed.owner === UNSET)) {
        const due = findDue(plain)
        if (due && plain.replace(/[，,。！!？?；;\s]/g, '').length <= 16) {
          const target = this.lastOpenTodo(line.at, (it) => it.due === UNSET)
          if (target) {
            target.due = dueLabel(due, now)
            touch(target)
            continue
          }
        }
      }
      if (!parsed) continue

      const id = hashId(parsed.kind, parsed.matter)
      const exist = this.items.find((it) => it.id === id)
      if (exist) {
        // 同一件事被再次提起：把之前没识别到的责任人 / 时限补上
        if (exist.owner === UNSET && parsed.owner !== UNSET) {
          exist.owner = parsed.owner
          exist.ownerFrom = parsed.ownerFrom
          touch(exist)
        }
        if (exist.due === UNSET && parsed.due !== UNSET) {
          exist.due = parsed.due
          touch(exist)
        }
        continue
      }
      const item: LiveFollowup = {
        id,
        kind: parsed.kind,
        owner: parsed.owner,
        matter: parsed.matter,
        due: parsed.due,
        speaker,
        source: sentence.replace(/[。！!]+$/, ''),
        at: line.at,
        ownerFrom: parsed.ownerFrom,
      }
      this.items.push(item)
      touch(item)
    }
    return changed
  }

  private lastOpenTodo(at: number, pred: (it: LiveFollowup) => boolean): LiveFollowup | null {
    for (let i = this.items.length - 1; i >= 0; i--) {
      const it = this.items[i]
      if (it.kind !== 'todo') continue
      if (at - it.at > this.linkWindowMs) return null
      if (pred(it)) return it
    }
    return null
  }
}
