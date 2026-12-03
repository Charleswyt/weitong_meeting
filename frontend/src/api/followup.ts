import { get, post, put } from '@/utils/request'

export interface MeetingFollowupVo {
  id: string
  kind: 'resolution' | 'todo' | string
  owner: string
  matter: string
  due: string
  done: boolean
  remindAt?: string
  meetingId: number
  title?: string
}

export function listFollowups(meetingId: number) {
  return get<MeetingFollowupVo[]>(`/api/v1/meetings/${meetingId}/followups`, { silent: true })
}

export function syncFollowups(
  meetingId: number,
  items: Array<{ id: string; kind: string; owner: string; matter: string; due: string }>,
) {
  return post<MeetingFollowupVo[]>(`/api/v1/meetings/${meetingId}/followups/sync`, { items }, { silent: true })
}

export function setFollowupDone(meetingId: number, followupId: string, done: boolean) {
  return put(`/api/v1/meetings/${meetingId}/followups/${encodeURIComponent(followupId)}/done`, { done }, { silent: true })
}

export function setFollowupRemind(meetingId: number, followupId: string, remindAt: string) {
  return put(
    `/api/v1/meetings/${meetingId}/followups/${encodeURIComponent(followupId)}/remind`,
    { remindAt },
    { silent: true },
  )
}

export function listDueFollowups() {
  return get<MeetingFollowupVo[]>('/api/v1/meetings/followups/reminders', { silent: true })
}
