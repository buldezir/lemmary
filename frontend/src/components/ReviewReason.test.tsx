import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'
import type { DocumentRecord } from '../lib/api/documents'
import { CardSummary, ReviewNotice, ReviewReason } from './ReviewReason'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, target, rel }: { children: ReactNode; target?: string; rel?: string }) => (
    <a target={target} rel={rel}>
      {children}
    </a>
  ),
}))

function doc(fields: Partial<DocumentRecord>): DocumentRecord {
  return { id: 'd1', title: 'Doc', processing_status: 'completed', ...fields } as DocumentRecord
}

const duplicate = doc({
  processing_status: 'needs_review',
  summary: 'An invoice.',
  duplicate_of: 'o1',
  expand: { duplicate_of: doc({ id: 'o1', title: 'Original' }) },
})

describe('CardSummary', () => {
  it('shows the summary, also of a document waiting for review', () => {
    expect(renderToStaticMarkup(<CardSummary document={duplicate} />)).toContain('An invoice.')
  })

  it('leaves an empty summary to the review reason', () => {
    expect(renderToStaticMarkup(<CardSummary document={doc({ summary: '' })} />)).toContain('No summary')
    expect(
      renderToStaticMarkup(<CardSummary document={doc({ processing_status: 'needs_review', summary: '' })} />),
    ).toBe('')
  })
})

describe('ReviewReason', () => {
  it('says nothing for a document that is not waiting', () => {
    expect(renderToStaticMarkup(<ReviewReason document={doc({ duplicate_of: 'o1' })} />)).toBe('')
  })

  it('names the original of a duplicate even when there is a summary', () => {
    const html = renderToStaticMarkup(<ReviewReason document={duplicate} />)
    expect(html).toContain('Possible duplicate of <a>Original</a>')
  })

  it('opens the original in a new tab when asked', () => {
    const html = renderToStaticMarkup(<ReviewReason document={duplicate} newTab />)
    expect(html).toContain('<a target="_blank" rel="noopener">Original</a>')
  })

  it('reports low confidence', () => {
    const html = renderToStaticMarkup(
      <ReviewReason document={doc({ processing_status: 'needs_review', confidence: 0.32 })} />,
    )
    expect(html).toContain('Low extraction confidence (32%).')
  })
})

describe('ReviewNotice', () => {
  const notice = (document: DocumentRecord, owned = true) =>
    renderToStaticMarkup(<ReviewNotice document={document} owned={owned} />)

  it('says nothing for a finished document', () => {
    expect(notice(doc({ confidence: 0.2 }))).toBe('')
  })

  it('explains low confidence against the threshold and how to finish', () => {
    const html = notice(doc({ processing_status: 'needs_review', confidence: 0.45, summary: 'A recipe.' }))
    expect(html).toContain('extraction confidence was 45%, below 50%.')
    expect(html).toContain('save your corrections or mark this document reviewed.')
  })

  it('never shows a confidence under the threshold as reaching it', () => {
    expect(notice(doc({ processing_status: 'needs_review', confidence: 0.499 }))).toContain(
      'extraction confidence was 49%, below 50%.',
    )
  })

  it('names no cause it cannot tell for a confident or unrecorded confidence', () => {
    for (const confidence of [0.92, 0]) {
      const html = notice(doc({ processing_status: 'needs_review', confidence }))
      expect(html).toContain('Waiting for your review. Check the details')
      expect(html).not.toContain('rule')
    }
  })

  it('names the original of a duplicate in any status', () => {
    const html = notice({ ...duplicate, processing_status: 'completed' })
    expect(html).toContain('Possible duplicate of <a>Original</a>.')
    expect(html).toContain('mark this one reviewed to keep both.')
  })

  it('leaves the next step to the owner', () => {
    const html = notice(doc({ processing_status: 'needs_review', confidence: 0.45 }), false)
    expect(html).toContain('below 50%.')
    expect(html).not.toContain('mark this document reviewed')
  })
})
