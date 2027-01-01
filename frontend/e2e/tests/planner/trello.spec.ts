import { test, expect } from '@playwright/test'
import { prepareImport, readTrello } from '../../../src/views/planner/trello'

test('Trello preview keeps list and card order, drops archives and imports only reviewed data', () => {
  const preview = readTrello(
    JSON.stringify({
      name: 'Demo',
      lists: [
        { id: 'q', name: 'Next', pos: 2 },
        { id: 'p', name: 'New', pos: 1 },
        { id: 'r', name: 'Hidden', closed: true },
      ],
      members: [{ id: 'member', fullName: 'Assignment', email: 'private@example.org' }],
      actions: [{ data: { text: 'private comment' } }],
      cards: [
        { id: 'c', idList: 'q', name: 'Later', pos: 8, attachments: [{ url: 'private' }] },
        {
          id: 'b',
          idList: 'q',
          name: 'First',
          pos: 2,
          labels: [{ name: 'Review' }],
          idMembers: ['member', 'unmatched'],
          due: '2027-01-15T12:00:00+05:30',
        },
        { id: 'd', idList: 'r', name: 'Hidden' },
        { id: 'e', idList: 'p', name: 'Archived', closed: true },
      ],
    }),
  )
  expect(preview.total).toBe(2)
  expect(preview.skipped).toBe(2)
  const body = prepareImport(preview, new Map([['member', 'local-id']]))
  expect(body.lists.map((l) => l.name)).toEqual(['New', 'Next'])
  expect(body.lists[1].cards.map((c) => c.title)).toEqual(['First', 'Later'])
  expect(body.lists[1].cards[0].details).toMatchObject({ members: ['local-id'], labels: ['Review'] })
  expect(body.lists[1].cards[0].due_at).toBe('2027-01-15T06:30:00.000Z')
  expect(JSON.stringify(body)).not.toMatch(/private|unmatched|Hidden|Archived/)
})

test('Trello preview fails before submission on invalid dates or duplicate IDs', () => {
  const card = { id: 'a', idList: 'one', name: 'A' }
  const preview = (cards: unknown[]) =>
    readTrello(JSON.stringify({ lists: [{ id: 'one', name: 'To do' }], cards }))
  expect(() => preview([card, card])).toThrow(/Duplicate/)
  expect(() => preview([{ ...card, due: 'invalid' }])).toThrow(/invalid due date/)
  expect(() => readTrello('{}')).toThrow(/board export/)
})
