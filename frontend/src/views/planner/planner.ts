export interface Board {
  id: string
  name: string
  organization_id: string
  owner_id: string
}
export interface Choice {
  id: string
  name: string
}
export interface Directory {
  members: Choice[]
  teams: Choice[]
}
export interface Column {
  id: string
  label: string
  routes?: string[]
}
export interface Assignments {
  members?: string[]
  teams?: string[]
  labels?: string[]
  notes?: string
}
export interface Card {
  details?: Assignments
  id: string
  title: string
  customer?: string
  contact_id?: string
  stage: string
  due_at?: string
  foreign: boolean
}
export interface Slot {
  id: string
  agent_id: string
  agent: string
  starts_at: string
  ends_at: string
  status: string
  customer?: string
  contact_id?: string
  notification?: string
  failure?: string
}
export interface BoardDetails {
  columns: Column[]
  team_ids?: string[]
  owner: boolean
  cards: Card[]
  shares: { id: string; label: string }[]
  workspaces: { id: string; name: string }[]
}
export function dateKey(d: Date) {
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, '0'),
    String(d.getDate()).padStart(2, '0'),
  ].join('-')
}
export function atDay(d: Date, delta: number) {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + delta)
}
export function timeLabel(s: string) {
  return new Date(s).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}
export function dayLabel(s: string) {
  return new Date(s).toLocaleDateString([], { day: 'numeric', month: 'short' })
}
