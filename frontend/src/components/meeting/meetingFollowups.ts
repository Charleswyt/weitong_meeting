export type FollowupKind = 'resolution' | 'todo'

export interface MeetingFollowup {
  id: string
  kind: FollowupKind
  owner: string
  matter: string
  due: string
}

const OWNER_STOP = new Set([
  '建议', '平台', '系统', '报告', '专家', '我们', '项目', '这个', '可以', '需要', '进行',
  '没有', '目前', '整个', '是否', '还是', '以及', '通过', '对于', '关于', '如果', '现在',
  '具体', '相关', '其中', '已经', '不要', '最好', '希望', '能够', '一个', '什么', '怎么',
  '用户', '团队', '合同', '成果', '模型', '场景', '数据', '网络', '边缘', '云端', '会议',
])

const DUE_RE = /时限[:：]\s*([^；;。]+)|截止(?:到|于)?[^，。；]{0,16}|(?:\d{4}年)?\d{1,2}月\d{1,2}日(?:前|之前)?|(?:本|下|这)?周[一二三四五六日天](?:前|之前|内)?|(?:今天|明天|后天|月底|年底|会后)(?:前|之前)?|\d+\s*个?\s*(?:工作日|天|周|月)内/

const ACTION_RE = /建议|需要|补充|核实|修改|增加|调整|完善|负责|跟进|提交|截止|落实|明确|提供|区分|规划|确认一下|补充进去/

function hashId(kind: string, matter: string) {
  let h = 0
  const s = kind + '\n' + matter
  for (let i = 0; i < s.length; i++) h = Math.imul(h, 31) + s.charCodeAt(i)
  return (h >>> 0).toString(36)
}

function cleanOwner(name: string) {
  const value = name.trim()
  if (!value || OWNER_STOP.has(value) || value.length > 12) return ''
  return value
}

export function readOwner(text: string, speaker = '') {
  const labeled = text.match(/责任人[:：]\s*([^\s；;，,。]{1,12})/)
  const by = text.match(/由([\u4e00-\u9fa5A-Za-z0-9]{1,8})负责/)
  const ask = text.match(/请([\u4e00-\u9fa5]{2,4})(?=负责|跟进|落实|完成|于|在|周|[0-9])/)
  const plain = text.match(/([\u4e00-\u9fa5]{2,4})负责/)
  for (const found of [labeled?.[1], by?.[1], ask?.[1], plain?.[1]]) {
    const owner = found ? cleanOwner(found) : ''
    if (owner) return owner
  }
  if (/我(?:来|负责)/.test(text)) {
    const self = cleanOwner(speaker)
    if (self) return self
  }
  return '未注明'
}

export function readDue(text: string) {
  const found = text.match(DUE_RE)
  if (!found) return '未注明'
  return (found[1] || found[0]).trim()
}

function matterOf(text: string) {
  const sentence = text.replace(/\s+/g, ' ').trim().split(/。/)[0]?.trim() || ''
  if (!sentence) return ''
  return sentence.length > 140 ? sentence.slice(0, 140) + '…' : sentence
}

function peelTranscript(line: string) {
  const matched = line.match(/^-\s*\[[^\]]+\]\s*(\S+)\s+([\s\S]+)$/)
  if (!matched) return { speaker: '', text: line.replace(/^[-*]\s*/, '').replace(/^\d+\.\s*/, '').trim() }
  return { speaker: matched[1], text: matched[2].trim() }
}

function pushItem(items: MeetingFollowup[], kind: FollowupKind, text: string, speaker = '') {
  const matter = matterOf(text)
  if (matter.length < 8 || matter === '暂无对应发言' || matter.startsWith('暂无决议')) return
  const item: MeetingFollowup = {
    id: hashId(kind, matter),
    kind,
    owner: readOwner(text, speaker),
    matter,
    due: readDue(text),
  }
  if (items.some((row) => row.id === item.id)) return
  items.push(item)
}

function parseStructured(body: string) {
  const start = body.search(/^##\s+会后跟进\s*$/m)
  if (start < 0) return null
  const rest = body.slice(start).split(/\n##\s+/)[0]
  if (/暂无决议或待办/.test(rest)) return []
  const items: MeetingFollowup[] = []
  for (const line of rest.split('\n')) {
    const matched = line.match(/^-\s*\[(决议|待办)\]\s*责任人：([^；]*)；事项：([^；]*)；时限：(.+)\s*$/)
    if (!matched) continue
    const kind: FollowupKind = matched[1] === '决议' ? 'resolution' : 'todo'
    const matter = matterOf(matched[3])
    if (!matter) continue
    items.push({
      id: hashId(kind, matter),
      kind,
      owner: cleanOwner(matched[2]) || '未注明',
      matter,
      due: matched[4].trim() || '未注明',
    })
  }
  return items
}

/** 从纪要正文识别决议和待办。有「会后跟进」清单时只用清单，否则扫描正文。 */
export function extractFollowups(body: string): MeetingFollowup[] {
  const structured = parseStructured(body)
  if (structured) return structured
  const items: MeetingFollowup[] = []
  let section: FollowupKind | 'other' = 'other'
  let speaker = ''
  let bucket = ''
  const flush = () => {
    const text = bucket.trim()
    bucket = ''
    if (!text) return
    const peeled = peelTranscript(text)
    const kind: FollowupKind | null =
      section === 'resolution' || /决议|决定采用|一致同意|确认采用|会议决定/.test(peeled.text)
        ? 'resolution'
        : section === 'todo' || ACTION_RE.test(peeled.text)
          ? 'todo'
          : null
    if (kind) pushItem(items, kind, peeled.text, peeled.speaker || speaker)
  }
  for (const raw of body.split('\n')) {
    const line = raw.trim()
    if (!line || line.startsWith('# ') || /^时间使用北京时间/.test(line)) continue
    if (/^##\s+(决定|决议)\b/.test(line)) {
      flush()
      section = 'resolution'
      continue
    }
    if (/^##\s+(行动项|待办)\b/.test(line)) {
      flush()
      section = 'todo'
      continue
    }
    if (/^##\s+/.test(line)) {
      flush()
      section = 'other'
      continue
    }
    if (/^评委\s*\d+/.test(line)) {
      flush()
      speaker = ''
      continue
    }
    if (/^\d+\.\s+/.test(line) || /^-\s+/.test(line)) {
      flush()
      bucket = line
      continue
    }
    bucket = bucket ? bucket + ' ' + line : line
  }
  flush()
  return items
}
