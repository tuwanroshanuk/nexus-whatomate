export interface Board {
  id: string
  name: string
  organization_id: string
  owner_id: string
}
export interface Card {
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
  owner: boolean
  cards: Card[]
  shares: { id: string; label: string }[]
  workspaces: { id: string; name: string }[]
}
export const stages = [
  { id: 'new', label: 'New', color: '#51658e' },
  { id: 'contacted', label: 'Contacted', color: '#073bfc' },
  { id: 'qualified', label: 'Qualified', color: '#7254bb' },
  { id: 'booked', label: 'Booked', color: '#0075bb' },
  { id: 'follow_up', label: 'Follow up', color: '#c05d10' },
  { id: 'won', label: 'Won', color: '#17388a' },
  { id: 'lost', label: 'Lost', color: '#a14c60' },
]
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
