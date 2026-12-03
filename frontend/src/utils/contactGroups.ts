export interface ContactGroup {
  id: string
  name: string
  userIds: number[]
}

const KEY = 'wt.contactGroups.v1'

function ownerKey(ownerId: number | string): string {
  return String(ownerId || '0')
}

export function loadContactGroups(ownerId: number | string): ContactGroup[] {
  try {
    const raw = localStorage.getItem(KEY)
    if (!raw) return []
    const all = JSON.parse(raw) as Record<string, ContactGroup[]>
    const list = all[ownerKey(ownerId)]
    if (!Array.isArray(list)) return []
    return list
      .filter((g) => g && typeof g.id === 'string' && typeof g.name === 'string')
      .map((g) => ({
        id: g.id,
        name: g.name.slice(0, 16),
        userIds: Array.isArray(g.userIds) ? g.userIds.filter((id) => typeof id === 'number' && id > 0) : [],
      }))
  } catch {
    return []
  }
}

export function saveContactGroups(ownerId: number | string, groups: ContactGroup[]) {
  let all: Record<string, ContactGroup[]> = {}
  try {
    const raw = localStorage.getItem(KEY)
    if (raw) all = JSON.parse(raw) as Record<string, ContactGroup[]>
  } catch {
    all = {}
  }
  all[ownerKey(ownerId)] = groups
  localStorage.setItem(KEY, JSON.stringify(all))
}
