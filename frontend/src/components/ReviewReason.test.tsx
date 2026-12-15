import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'
import type { DocumentRecord } from '../lib/api/documents'
import { CardSummary, ReviewReason } from './ReviewReason'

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
