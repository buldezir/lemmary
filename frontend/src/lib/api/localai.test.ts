import { describe, expect, it } from 'vitest'

import { assetsFor, formatMB, type LocalAIStatus } from './localai'

const asset = (id: string, size: number) => ({ id, size, state: 'absent' as const, done: 0 })

describe('assetsFor', () => {
  it('lists each asset a set of models needs once, in status order', () => {
    const status: LocalAIStatus = {
      assets: [asset('llama', 22), asset('embeddinggemma', 334), asset('lit', 13), asset('tessdata', 9), asset('ocria', 72)],
      models: [
        { job: 'embed', id: 'embeddinggemma-300m', assets: ['llama', 'embeddinggemma'], licences: ['gemma'], ready: false },
        { job: 'ocr', id: 'tesseract', assets: ['lit', 'tessdata'], licences: [], ready: false },
        { job: 'ocr', id: 'ocria-nano', assets: ['lit', 'ocria'], licences: ['ocria'], ready: false },
      ],
      licences: [],
    }
    const ids = assetsFor(status, [
      { job: 'ocr', id: 'ocria-nano' },
      { job: 'ocr', id: 'tesseract' },
    ]).map((a) => a.id)
    expect(ids).toEqual(['lit', 'tessdata', 'ocria'])
    expect(assetsFor(status, [{ job: 'embed', id: 'unknown' }])).toEqual([])
  })

  it('never shows a non-empty download as 0 MB', () => {
    expect(formatMB(18_383)).toBe('1 MB')
    expect(formatMB(0)).toBe('0 MB')
    expect(formatMB(333_590_944)).toBe('334 MB')
  })
})
