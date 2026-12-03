import type { TalkFloor } from '@/api/meeting'

export type TalkScope = 'all' | 'group' | 'individual'
export type TalkDuplex = 'full' | 'half'

/** 把服务端/本地呼叫归一成可安全渲染的形状。 */
export function normalizeTalkFloor(floor?: Partial<TalkFloor> | null): TalkFloor {
  const scope =
    floor?.scope === 'individual' || floor?.scope === 'group' || floor?.scope === 'all'
      ? floor.scope
      : 'all'
  const duplex = floor?.duplex === 'half' || floor?.duplex === 'full' ? floor.duplex : 'full'
  return {
    scope,
    duplex,
    audience: floor?.audience || [],
    holderId: floor?.holderId || '',
    locked: !!floor?.locked,
  }
}

export function inTalkAudience(floor: TalkFloor, id: string): boolean {
  if (!floor.scope || floor.scope === 'all') return true
  return (floor.audience || []).includes(id)
}

export function talkReasonText(reason?: string): string {
  if (reason === 'busy') return '有人正在讲话，暂时不能打断'
  if (reason === 'group') return '请先勾选至少一位组呼成员'
  if (reason === 'target') return '请先选择一位单呼对象'
  if (reason === 'audience') return '你不在这次呼叫里'
  if (reason === 'duplex') return '全双工直接开麦，不用抢话权'
  return '这次没能切换呼叫'
}

/** 语音模式下，我是否该听到 ownerId 的麦。 */
export function canHearTalkOwner(floor: TalkFloor, myId: string, ownerId: string): boolean {
  if (!inTalkAudience(floor, myId) || !inTalkAudience(floor, ownerId)) return false
  if (floor.duplex === 'half') return !!floor.holderId && ownerId === floor.holderId
  return true
}
