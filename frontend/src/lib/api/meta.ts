import { t } from '../../i18n'
import { apiFetch } from '../apiClient'
import { setAlwaysRequireReview } from '../reviewPolicy'

export const DEFAULT_APP_NAME = 'Lemmary'
export const DEFAULT_ACCENT = '#6e2620'

export type AppMeta = {
  appName: string
  accent: string
  /**
   * A hosting provider runs this instance and owns its AI configuration,
   * timeouts and worker settings. `undefined` is in-flight or failed:
   * treat as managed. Defaulting to false flashes those sections, and Save
   * would send fields the server rejects, failing the whole patch.
   */
  managed?: boolean
  /**
   * Whether every AI-extracted document waits in the review Inbox. Unknown
   * reads as off, which is the behaviour before the flag existed.
   */
  alwaysRequireReview?: boolean
  /**
   * Whether a web-search provider is bound, which is what lets a chat offer the
   * web toggle at all. Unknown reads as off: a toggle that cannot work is a dead
   * end, and the tools are metered.
   */
  webSearch?: boolean
  /** ISO 639-1 code the OCR text can be translated into; empty when no result language is set. */
  resultLanguage?: string
  /** Whether INGEST_DIR is set, which is what makes the Settings Ingest tab worth showing. */
  ingestDir?: boolean
  /** Whether INGEST_IMAP_ENABLED is set; shows the mailbox half of the Ingest tab. */
  ingestImap?: boolean
  /** Whether FEEDBACK_ENABLED leaves the Feedback dialog on. */
  feedback?: boolean
  /** Whether AUTH_HANDOFF_ENABLED lets a link hand a session over, which it does while there is one account. */
  authHandoff?: boolean
  /** When a hosted instance stops taking changes (ms since the epoch); absent for any other. */
  writableUntil?: number
  /** LEMMARY_VERSION and LEMMARY_REVISION baked into the image; empty for a local build. */
  version?: string
  revision?: string
}

// One request per page load, shared by three components and the auth gate --
// which has to have the answer before the first route renders, because
// always_require_review decides what a documents-list URL means.
let pending: Promise<AppMeta> | null = null

export function getAppMeta(): Promise<AppMeta> {
  pending ??= fetchAppMeta()
  return pending
}

type Listener = () => void

const listeners = new Set<Listener>()

/**
 * Forgetting the cache is not enough on its own: nothing re-reads it, so the
 * nav kept offering yesterday's answer until a reload. Same shape as
 * lib/documentEvents.ts.
 */
export function onAppMetaChanged(listener: Listener): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

/** Forgets the cached meta, so the next read sees a just-saved setting. */
export function invalidateAppMeta(): void {
  pending = null
  // Copied first: a listener that unsubscribes itself while we notify must not
  // shorten the set we are walking.
  for (const listener of [...listeners]) {
    listener()
  }
}

async function fetchAppMeta(): Promise<AppMeta> {
  try {
    const data = await apiFetch<{
      app_name?: string
      accent?: string
      managed?: boolean
      always_require_review?: boolean
      web_search?: boolean
      ingest_dir?: boolean
      ingest_imap?: boolean
      feedback?: boolean
      auth_handoff?: boolean
      result_language?: string
      writable_until?: string
      version?: string
      revision?: string
    }>('/api/app/meta', {
      public: true,
      fallbackError: t('meta.loadFailed'),
    })
    const appName = typeof data.app_name === 'string' ? data.app_name.trim() : ''
    const accent = typeof data.accent === 'string' ? data.accent.trim() : ''
    setAlwaysRequireReview(data.always_require_review === true)
    const writableUntil = typeof data.writable_until === 'string' ? Date.parse(data.writable_until) : NaN
    return {
      appName: appName || DEFAULT_APP_NAME,
      accent: accent || DEFAULT_ACCENT,
      managed: data.managed === true,
      alwaysRequireReview: data.always_require_review === true,
      webSearch: data.web_search === true,
      ingestDir: data.ingest_dir === true,
      ingestImap: data.ingest_imap === true,
      feedback: data.feedback === true,
      authHandoff: data.auth_handoff === true,
      resultLanguage: typeof data.result_language === 'string' ? data.result_language : '',
      writableUntil: Number.isNaN(writableUntil) ? undefined : writableUntil,
      version: typeof data.version === 'string' ? data.version : '',
      revision: typeof data.revision === 'string' ? data.revision : '',
    }
  } catch {
    // A name and accent have safe defaults; who owns AI configuration does not.
    // Not cached, so the next caller retries.
    pending = null
    return { appName: DEFAULT_APP_NAME, accent: DEFAULT_ACCENT }
  }
}

/** Set from GET /api/app/update; version and url only for a release image. */
export type UpdateStatus = {
  available: boolean
  version?: string
  url?: string
}

export function getUpdateStatus() {
  return apiFetch<UpdateStatus>('/api/app/update', {
    fallbackError: t('rootLayout.updateCheckFailed'),
  })
}

export type SetupStatus = {
  needs_admin: boolean
  needs_config: boolean
  has_ocr: boolean
  has_llm: boolean
  provider_count: number
}

export function getSetupStatus() {
  return apiFetch<SetupStatus>('/api/app/setup/status', {
    public: true,
    fallbackError: t('meta.setupStatusFailed'),
  })
}

export function createSetupAdmin(email: string, password: string, passwordConfirm: string) {
  return apiFetch<{ email?: string; id?: string }>('/api/app/setup/admin', {
    method: 'POST',
    public: true,
    body: { email, password, passwordConfirm },
    fallbackError: t('meta.createAdminFailed'),
  })
}
