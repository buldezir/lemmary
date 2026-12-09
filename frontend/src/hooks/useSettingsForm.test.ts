import { describe, expect, it } from 'vitest'

import { keepEdits } from './useSettingsForm'

describe('keepEdits', () => {
  it('takes the server value only for fields left as they were', () => {
    const before = { extract_model: 'a', ocr_model: '' }
    const current = { extract_model: 'edited', ocr_model: '' }
    const next = { extract_model: 'a', ocr_model: 'tesseract' }
    expect(keepEdits(current, before, next)).toEqual({ extract_model: 'edited', ocr_model: 'tesseract' })
  })

  it('seeds the form on the first load', () => {
    expect(keepEdits(null, null, { a: 1 })).toEqual({ a: 1 })
  })
})
