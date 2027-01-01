import { afterEach, expect, test, vi } from 'vitest'
import { searchStream } from './ai'
import { pb } from '../pb'

afterEach(() => {
  vi.unstubAllGlobals()
  pb.authStore.clear()
})

// The server runs in UTC, so "this year" asked just after midnight is only
// right when the question says where it was asked.
test('a search question carries the time zone it was asked in', async () => {
  const payload = btoa(JSON.stringify({ exp: 4102444800 }))
  pb.authStore.save(`h.${payload}.s`, { id: 'me', collectionId: 'users', collectionName: 'users' })
  let body: Record<string, unknown> = {}
  vi.stubGlobal('fetch', vi.fn(async (_url: string, init: RequestInit) => {
    body = JSON.parse(String(init.body))
    return new Response('data: {"type":"done"}\n\n', { headers: { 'Content-Type': 'text/event-stream' } })
  }))
  await searchStream({ content: 'invoices from this year', mode: 'research', runId: 'r1' }, () => {})
  expect(body.content).toBe('invoices from this year')
  expect(body.time_zone).toBe(Intl.DateTimeFormat().resolvedOptions().timeZone)
})
