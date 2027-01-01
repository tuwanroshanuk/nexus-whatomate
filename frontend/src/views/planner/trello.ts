// Convert a board export locally. Never upload source actions, comments,
// attachment URLs, email addresses, credentials or unmatched account IDs.
type RecordData = Record<string, unknown>
type SourceMember = { id: string; name: string }
function record(v: unknown): RecordData {
  if (!v || typeof v !== 'object' || Array.isArray(v)) throw Error('Choose a Trello board JSON export.')
  return v as RecordData
}
function array(v: unknown) {
  return Array.isArray(v) ? v : []
}
function title(v: unknown, limit: number, kind: string) {
  if (typeof v !== 'string' || !v.trim() || Array.from(v.trim()).length > limit)
    throw Error('Each ' + kind + ' needs a name of up to ' + limit + ' characters.')
  return v.trim()
}
function rows(v: unknown) {
  return array(v)
    .map(record)
    .filter((r) => !r.closed)
    .sort((a, b) => Number(a.pos || 0) - Number(b.pos || 0))
}
function id(v: unknown) {
  if (typeof v !== 'string' || !v.trim() || v.length > 128)
    throw Error('A Trello list or card ID is missing or invalid.')
  return v
}
export function readTrello(source: string) {
  const board = record(JSON.parse(source.replace(/^\uFEFF/, '')))
  if (!Array.isArray(board.cards) || !Array.isArray(board.lists))
    throw Error('Choose a board export with lists and cards.')
  const active = rows(board.lists)
  if (!active.length || active.length > 96) throw Error('Import between 1 and 96 active lists.')
  const seen = new Set<string>()
  const users = new Map<string, SourceMember>()
  for (const v of array(board.members)) {
    const m = record(v)
    if (typeof m.id === 'string')
      users.set(m.id, { id: m.id, name: String(m.fullName || m.username || 'Member') })
  }
  const used = new Set<string>()
  const cards = rows(board.cards)
  const lists = active.map((list) => {
    const listID = id(list.id)
    if (seen.has(listID)) throw Error('Duplicate list ID in this file.')
    seen.add(listID)
    const items = cards
      .filter((c) => c.idList === listID)
      .map((c) => {
        const key = id(c.id)
        if (seen.has(key)) throw Error('Duplicate card ID in this file.')
        seen.add(key)
        const members = [...new Set(array(c.idMembers).map(id))]
        members.forEach((m) => used.add(m))
        const labels = [
          ...new Set(
            array(c.labels).map((t) => {
              const l = record(t)
              return String(l.name || l.color || 'Label').trim()
            }),
          ),
        ].filter(Boolean)
        const notes = typeof c.desc === 'string' ? c.desc : ''
        if (new TextEncoder().encode(notes).length > 50000) throw Error('A card description exceeds 50 KB.')
        if (c.due && (typeof c.due !== 'string' || !Number.isFinite(Date.parse(c.due))))
          throw Error('A card has an invalid due date.')
        return {
          title: title(c.name, 512, 'card'),
          due_at: c.due ? new Date(String(c.due)).toISOString() : null,
          notes,
          labels,
          members,
        }
      })
    return { name: title(list.name, 100, 'list'), cards: items }
  })
  const total = lists.reduce((sum, l) => sum + l.cards.length, 0)
  if (total > 5000) throw Error('This board has more than 5,000 active cards.')
  const extras = ['Booked', 'Follow up', 'Won']
  if (lists.some((l) => l.name.toLowerCase() === 'new')) extras.push('Contacted')
  return {
    name: String(board.name || 'Imported board').slice(0, 90),
    lists,
    total,
    skipped: board.cards.length - total,
    extra: extras.filter((x) => !lists.some((l) => l.name.toLowerCase() === x.toLowerCase())),
    members: Array.from(used, (m) => users.get(m) || { id: m, name: 'Member …' + m.slice(-6) }),
  }
}
export function prepareImport(board: ReturnType<typeof readTrello>, mapping: Map<string, string>) {
  const result = {
    name: board.name.trim(),
    lists: board.lists.map((l) => ({
      name: l.name,
      cards: l.cards.map((c) => ({
        title: c.title,
        due_at: c.due_at,
        details: {
          notes: c.notes,
          labels: c.labels,
          members: [...new Set(c.members.map((m) => mapping.get(m)).filter(Boolean))],
        },
      })),
    })),
  }
  if (new TextEncoder().encode(JSON.stringify(result)).length > 3500000)
    throw Error('Reviewed content exceeds 3.5 MB. Split this board before importing.')
  return result
}
