import { Link } from '@tanstack/react-router'
import { useState } from 'react'
import { t, tNode } from '../i18n'
import { SHARED_TAG_NAME, type DocumentRecord } from '../lib/api/documents'
import { CORRESPONDENT_FIELD_ID, DOCUMENT_TYPE_FIELD_ID, optionName } from '../lib/api/customFields'
import { pb } from '../lib/pb'
import {
  canMarkReviewed as reviewable,
  DOCUMENT_STATUS_LABELS,
  DOCUMENT_STATUS_STYLES,
  reviewReason,
} from '../lib/documentStatus'
import { summarizeJob, type ProcessingJobRecord } from '../lib/processing'
import { pendingTagSuggestions } from '../lib/tagSuggestions'
import { ProcessingStatus } from './ProcessingStatus'
import { SuggestedTags } from './SuggestedTags'
import { Button } from './ui'

type Props = {
  document: DocumentRecord
  selectable?: boolean
  selected?: boolean
  onToggleSelect?: (id: string) => void
  /** Omit to hide the button; it shows only for a document that is waiting. */
  onMarkReviewed?: (id: string) => void
  /** Omit to leave the tag chips as plain text, on a list with no tags filter. */
  onFilterTag?: (tagId: string) => void
  markingReviewed?: boolean
  /**
   * The newest processing job of a failed or waiting document, when the list
   * fetched one. It says what the status badge cannot: which step failed and
   * why, or which tags the AI proposed for the reviewer.
   */
  job?: ProcessingJobRecord
  /** Omit to hide the AI's tag suggestions. */
  onAcceptSuggestedTag?: (id: string, name: string) => void
  /** An accept is in flight; the chips wait for it. */
  acceptingSuggestion?: boolean
  /** The first page's image, shown in place of the summary. */
  previewUrl?: string
  /** The image did not load; the card has gone back to its summary. */
  onPreviewError?: () => void
}

/** Reads as a tag but is not one: it says the document belongs to another account. */
export function SharedChip() {
  return (
    <span className="border border-oxblood/40 bg-oxblood/5 px-1.5 py-0.5 text-[11px] font-medium text-oxblood">
      {SHARED_TAG_NAME}
    </span>
  )
}

function CardDescription({ document }: { document: DocumentRecord }) {
  const summary = document.summary?.trim()
  if (summary) {
    return <p className="line-clamp-3 text-sm text-ink-muted">{summary}</p>
  }
  if (document.processing_status !== 'needs_review') {
    return <p className="line-clamp-3 text-sm text-ink-muted">{t('documentCard.noSummary')}</p>
  }

  // With no summary to show, say why the document is waiting instead.
  return <ReviewReason document={document} />
}

function ReviewReason({ document }: { document: DocumentRecord }) {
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

export function DocumentCard({
  document,
  selectable,
  selected,
  onToggleSelect,
  onMarkReviewed,
  markingReviewed,
  onFilterTag,
  job,
  onAcceptSuggestedTag,
  acceptingSuggestion,
  previewUrl,
  onPreviewError,
}: Props) {
  // Keyed by URL: a fresh token gives the image a new address and another try.
  const [failedUrl, setFailedUrl] = useState<string>()
  const imageUrl = previewUrl !== failedUrl ? previewUrl : undefined
  const tags = document.expand?.tags ?? []
  const suggestions =
    onAcceptSuggestedTag && document.processing_status === 'needs_review'
      ? pendingTagSuggestions(job, tags.map((tag) => tag.name))
      : []
  const correspondent = optionName(document, CORRESPONDENT_FIELD_ID)
  const documentType = optionName(document, DOCUMENT_TYPE_FIELD_ID)
  const title = document.title || t('common.untitledDocument')
  const shared = Boolean(pb.authStore.record?.id) && document.user !== pb.authStore.record?.id
  // A shared document is read-only, so its own owner's review is not the
  // reader's to clear.
  const canMarkReviewed =
    Boolean(onMarkReviewed) && !shared && reviewable(document)
  const status = DOCUMENT_STATUS_STYLES[document.processing_status]
  // Over the preview they sit on the page's bottom edge, each on its own backing,
  // and the rows that do not fit in the lower part of the page are cut off.
  const tagChips = (shared || tags.length > 0) && (
    <div
      className={`flex flex-wrap gap-1.5 ${imageUrl ? 'absolute inset-x-2 bottom-2 max-h-[45%] overflow-hidden *:bg-surface *:shadow-sm *:shadow-scrim/10' : ''}`}
    >
      {/* Wrapped, so the overlay's backing goes under the chip's own tint rather than over it. */}
      {shared && (
        <span className="flex">
          <SharedChip />
        </span>
      )}
      {tags.map((tag) =>
        onFilterTag ? (
          // Above the full-bleed link, like the checkbox, so a click
          // filters the list instead of opening the document.
          <button
            key={tag.id}
            type="button"
            aria-label={t('documentCard.filterBy', { name: tag.name })}
            className="relative z-10 pointer-events-auto border border-line px-1.5 py-0.5 text-[11px] text-ink-muted transition-colors hover:border-ink hover:text-ink"
            style={{ borderColor: tag.color || undefined }}
            onClick={() => onFilterTag(tag.id)}
          >
            {tag.name}
          </button>
        ) : (
          <span
            key={tag.id}
            className="border border-line px-1.5 py-0.5 text-[11px] text-ink-muted"
            style={{ borderColor: tag.color || undefined }}
          >
            {tag.name}
          </span>
        ),
      )}
    </div>
  )

  return (
    <article
      data-document-id={document.id}
      className={`relative flex flex-col border bg-surface p-4 transition-colors hover:bg-bright hover:shadow-sm hover:shadow-scrim/10 ${
        selected ? 'border-oxblood ring-1 ring-oxblood' : status.border
      }`}
    >
      <Link
        to="/document/$documentId"
        params={{ documentId: document.id }}
        aria-label={title}
        className="absolute inset-0 z-0 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-oxblood"
      />
      <div className="pointer-events-none relative flex flex-col gap-2.5">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            {/* Sits above the full-bleed link so ticking it does not navigate. */}
            {selectable && !shared && (
              <input
                type="checkbox"
                checked={Boolean(selected)}
                onChange={() => onToggleSelect?.(document.id)}
                aria-label={t('documentCard.select', { title })}
                className="relative z-10 pointer-events-auto h-4 w-4 cursor-pointer rounded border-line-strong text-oxblood focus:ring-oxblood"
              />
            )}
            <span
              className={`inline-flex px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-[0.14em] ${status.badge}`}
            >
              {DOCUMENT_STATUS_LABELS[document.processing_status]}
            </span>
          </div>
          {document.document_date && (
            <span className="font-mono text-xs tabular-nums text-ink-soft">{document.document_date.slice(0, 10)}</span>
          )}
        </div>

        <div className="border-t border-line pt-2.5">
          <h3 className="font-display text-lg font-semibold leading-snug text-ink">{title}</h3>
          <p className="mt-1 text-[11px] font-medium uppercase tracking-[0.08em] text-ink-soft">
            {[documentType || t('documentCard.unknownType'), correspondent]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </div>

        {imageUrl ? (
          <>
            <div className="relative overflow-hidden">
              <img
                src={imageUrl}
                alt=""
                loading="lazy"
                onError={() => {
                  setFailedUrl(imageUrl)
                  onPreviewError?.()
                }}
                // ponytail: the box is an A4 page less its bottom fifth; other
                // shapes are cropped to it too, measure naturalWidth/Height if that bites.
                className="aspect-[1/1.13] w-full border border-line bg-bright object-cover object-top"
              />
              {tagChips}
            </div>
            {/* The image stands in for the summary, not for why the document waits. */}
            {document.processing_status === 'needs_review' && <ReviewReason document={document} />}
          </>
        ) : (
          <CardDescription document={document} />
        )}

        <ProcessingStatus summary={summarizeJob(document.processing_status === 'failed' ? job : null)} />

        {!imageUrl && tagChips}

        {/* Above the full-bleed link, like the tag filter chips. */}
        <SuggestedTags
          names={suggestions}
          disabled={markingReviewed || acceptingSuggestion}
          className="relative z-10 pointer-events-auto"
          onAccept={(name) => onAcceptSuggestedTag?.(document.id, name)}
        />

        {canMarkReviewed && (
          <div className="flex justify-end">
            {/* Above the full-bleed link, like the checkbox, so a click clears
                the document instead of opening it. */}
            <Button
              variant="secondary"
              size="xs"
              disabled={markingReviewed}
              onClick={() => onMarkReviewed?.(document.id)}
              className="relative z-10 pointer-events-auto"
            >
              {markingReviewed ? t('documentCard.marking') : t('documentCard.markReviewed')}
            </Button>
          </div>
        )}
      </div>
    </article>
  )
}
