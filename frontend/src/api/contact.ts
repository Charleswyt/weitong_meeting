import { del, get, post, put } from '@/utils/request'

import type { components } from '@/types/api.gen'

export type ContactVo = components['schemas']['ContactVo'] & {
  /** 共同参加过的会议次数。当前会议服务尚未返回时缺省。 */
  meetingCount?: number
  /** 最近一次共同参会时刻。没有记录时为 ""。 */
  lastMeetingAt?: string
}
export type ContactInviteResult = components['schemas']['ContactInviteResult']

export function listContacts() {
  return get<ContactVo[]>('/api/v1/contacts/')
}

export function searchUsers(keyword: string) {
  return get<ContactVo[]>('/api/v1/contacts/search', { params: { keyword } })
}

export function addContact(userId: number, remark = '') {
  return post('/api/v1/contacts/', { userId, remark })
}

export function removeContact(userId: number) {
  return del(`/api/v1/contacts/${userId}`)
}

export function updateContactRemark(userId: number, remark: string) {
  return put(`/api/v1/contacts/${userId}/remark`, { remark })
}

export function inviteContacts(meetingId: number, userIds: number[], joinUrl = '') {
  return post<ContactInviteResult>('/api/v1/contacts/invite', { meetingId, userIds, joinUrl })
}

export function contactLabel(c: Pick<ContactVo, 'remark' | 'displayName' | 'username'>): string {
  return c.remark || c.displayName || c.username
}
