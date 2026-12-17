import type { ReactNode } from 'react'
import { Link } from '@tanstack/react-router'
import { t, tNode } from '../i18n'
import type { DocumentRecord } from '../lib/api/documents'
import { LOW_CONFIDENCE_THRESHOLD, reviewReason } from '../lib/documentStatus'

/** The summary, or a placeholder unless the review reason below takes its place. */
export function CardSummary({ document }: { document: DocumentRecord }) {
  const summary = document.summary?.trim()
  if (!summary && document.processing_status === 'needs_review') {
    return null
  }
  return <p className="line-clamp-3 text-sm text-ink-muted">{summary || t('documentCard.noSummary')}</p>
}

/**
 * Why a document waits for review; nothing for one that does not. `newTab`
 * opens the original of a duplicate beside the list, for a page whose
 * selection a navigation would lose.
 */
export function ReviewReason({ document, newTab }: { document: DocumentRecord; newTab?: boolean }) {
  if (document.processing_status !== 'needs_review') {
    return null
  }
  switch (reviewReason(document)) {
    case 'duplicate': {
      const originalTitle =
        document.expand?.duplicate_of?.title?.trim() || t('documentCard.anotherDocument')
      return (
        <p className="line-clamp-3 text-sm text-amber-800">
          {tNode('documentCard.possibleDuplicate', {
            link: (
              <Link
                to="/document/$documentId"
                params={{ documentId: document.duplicate_of! }}
                {...(newTab ? { target: '_blank', rel: 'noopener' } : {})}
                className="relative z-10 pointer-events-auto font-medium underline underline-offset-2 hover:text-amber-950"
              >
                {originalTitle}
              </Link>
            ),
          })}
        </p>
      )
    }
    case 'low_confidence': {
      const pct = Math.round((document.confidence ?? 0) * 100)
      return (
        <p className="line-clamp-3 text-sm text-amber-800">
          {t('documentCard.lowConfidence', { pct })}
        </p>
      )
    }
    default:
      return (
        <p className="line-clamp-3 text-sm text-amber-800">{t('documentCard.waitingForReview')}</p>
      )
  }
}

/**
 * The document page's banner: why the document waits and, for its owner, how
 * to finish the review. A duplicate says so in any status.
 */
export function ReviewNotice({ document, owned }: { document: DocumentRecord; owned: boolean }) {
  if (!document.duplicate_of && document.processing_status !== 'needs_review') {
    return null
  }
  let reason: ReactNode
  let hint = t('documentPage.checkReview')
  switch (reviewReason(document)) {
    case 'duplicate':
      reason = tNode('documentPage.duplicateOf', {
        link: (
          <Link
            to="/document/$documentId"
            params={{ documentId: document.duplicate_of! }}
            className="font-medium underline"
          >
            {document.expand?.duplicate_of?.title?.trim() || document.duplicate_of}
          </Link>
        ),
      })
      hint = t('documentPage.duplicateReview')
      break
    case 'low_confidence':
      reason = t('documentPage.lowConfidence', {
        pct: Math.round((document.confidence ?? 0) * 100),
        min: Math.round(LOW_CONFIDENCE_THRESHOLD * 100),
      })
      break
    default:
      reason = t('documentPage.waitingForReview', { setting: t('settingsProcessing.alwaysReview') })
  }
  return (
    <div className="rounded-xs border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
      {reason}
      {owned && <> {hint}</>}
    </div>
  )
}
