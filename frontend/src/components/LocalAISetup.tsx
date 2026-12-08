import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'

import { t, tNode } from '../i18n'
import {
  acceptLocalAILicence,
  assetsFor,
  EMBEDDING_MODEL,
  formatMB,
  getLocalAIStatus,
  getOCRiaLicenceText,
  installLocalAIModel,
  OCRIA,
  TESSERACT,
  type LocalChoice,
  type LocalJobs,
  type LocalAIStatus,
} from '../lib/api/localai'
import type { AIProvider } from '../lib/api/providers'
import { Button, DocsLink, fieldHintClassName, labelTextClassName } from './ui'

const POLL_MS = 1000
const GEMMA_POLICY = 'https://ai.google.dev/gemma/prohibited_use_policy'

type Choice = LocalChoice


/**
 * Sets up the built-in Lemmary Local AI provider: what will be downloaded,
 * the licences that apply, and the downloads themselves. Jobs are bound on the
 * server once their files verify, so closing this early loses nothing.
 */
export function LocalAISetup({
  provider,
  jobs,
  manage,
  onClose,
  onStarted,
  next,
}: {
  provider: AIProvider
  jobs: LocalJobs
  /** Reopened from the provider row: skip the introduction. */
  manage: boolean
  onClose: () => void
  /** Told what is being installed, once the downloads have started. */
  onStarted?: (chosen: Choice[]) => void
  /**
   * The first-run wizard's way on, in place of Close. Offered once OCR is
   * ready, which setup cannot complete without; embeddings may still be
   * downloading, and bind on their own when done.
   */
  next?: string
}) {
  const [status, setStatus] = useState<LocalAIStatus | null>(null)
  const [step, setStep] = useState<'intro' | 'choose' | 'confirm' | 'progress'>(manage ? 'choose' : 'intro')
  // Null until chosen: a licence is accepted by picking it, never by default.
  const [embedChoice, setEmbed] = useState<'gemma' | 'skip' | 'keep' | null>(null)
  const [ocrChoice, setOcr] = useState<'ocria' | 'tesseract' | 'keep' | null>(null)
  const [ocriaText, setOcriaText] = useState('')
  const [chosen, setChosen] = useState<Choice[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    const load = () =>
      getLocalAIStatus()
        .then((next) => active && setStatus(next))
        .catch((err: unknown) => active && setError(err instanceof Error ? err.message : t('localAi.loadFailed')))
    void load()
    if (step !== 'progress') return () => void (active = false)
    const timer = window.setInterval(() => void load(), POLL_MS)
    return () => {
      active = false
      window.clearInterval(timer)
    }
  }, [step])

  useEffect(() => {
    if (step !== 'choose' || ocriaText) return
    getOCRiaLicenceText()
      .then(setOcriaText)
      .catch(() => setOcriaText(t('localAi.licenceTextFailed')))
  }, [step, ocriaText])

  if (!status) {
    return <p className="text-sm text-ink-soft">{error || t('localAi.loading')}</p>
  }

  const size = (models: Choice[]) => formatMB(assetsFor(status, models).reduce((n, a) => n + a.size, 0))
  const accepted = (id: string) => status.licences.some((l) => l.id === id && l.accepted)
  // What is already in place is preselected; anything needing a new
  // acceptance is not.
  const embed =
    embedChoice ??
    (jobs.here.embedding ? 'gemma' : jobs.elsewhere.embedding ? 'keep' : null)
  const ocr =
    ocrChoice ??
    (jobs.here.ocr === OCRIA ? 'ocria' : jobs.elsewhere.ocr ? 'keep' : 'tesseract')

  // confirmed is set once the admin has seen what Tesseract costs, and by a
  // retry, which repeats a choice already made.
  async function start(event?: FormEvent, confirmed = false) {
    event?.preventDefault()
    if (ocr === 'tesseract' && jobs.here.ocr !== TESSERACT && !confirmed) {
      setStep('confirm')
      return
    }
    const next: Choice[] = []
    if (embed === 'gemma') next.push({ job: 'embed', id: EMBEDDING_MODEL })
    if (ocr !== 'keep') next.push({ job: 'ocr', id: ocr === 'ocria' ? OCRIA : TESSERACT })
    if (next.length === 0) {
      onClose()
      return
    }
    try {
      setBusy(true)
      setError('')
      if (embed === 'gemma' && !accepted('gemma')) await acceptLocalAILicence('gemma')
      if (ocr === 'ocria' && !accepted('ocria')) await acceptLocalAILicence('ocria')
      for (const choice of next) {
        setStatus(await installLocalAIModel(provider.id, choice.job, choice.id))
      }
      setChosen(next)
      onStarted?.(next)
      setStep('progress')
    } catch (err) {
      setError(err instanceof Error ? err.message : t('localAi.installFailed'))
    } finally {
      setBusy(false)
    }
  }

  if (step === 'intro') {
    return (
      <div className="flex flex-col gap-3 text-sm text-ink-muted">
        <p>{t('localAi.intro')}</p>
        <ul className="flex list-disc flex-col gap-1 pl-5">
          <li>{t('localAi.introOcr', { size: size([{ job: 'ocr', id: TESSERACT }]) })}</li>
          <li>{t('localAi.introOcria', { size: formatMB(status.assets.find((a) => a.id === 'ocria')?.size ?? 0) })}</li>
          <li>{t('localAi.introEmbed', { size: size([{ job: 'embed', id: EMBEDDING_MODEL }]) })}</li>
        </ul>
        <p className={fieldHintClassName}>{t('localAi.introCpu')}</p>
        <p className={fieldHintClassName}>{t('localAi.introGeneral')}</p>
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={() => setStep('choose')}>{t('setupWizard.continue')}</Button>
        </div>
      </div>
    )
  }

  if (step === 'choose') {
    return (
      <form className="flex flex-col gap-4 text-sm" onSubmit={(event) => void start(event)}>
        <fieldset className="flex flex-col gap-2">
          <legend className={`${labelTextClassName} mb-1`}>{t('localAi.gemmaTitle')}</legend>
          <p className="text-ink-muted">{t('localAi.gemmaSummary')}</p>
          <p className={fieldHintClassName}>
            {tNode('localAi.gemmaLinks', {
              terms: <DocsLink href="https://ai.google.dev/gemma/terms">{t('localAi.gemmaTerms')}</DocsLink>,
              policy: <DocsLink href={GEMMA_POLICY}>{t('localAi.gemmaPolicy')}</DocsLink>,
            })}
          </p>
          <Radio name="local-ai-embed" checked={embed === 'gemma'} onChange={() => setEmbed('gemma')}>
            {t('localAi.gemmaAccept', { size: size([{ job: 'embed', id: EMBEDDING_MODEL }]) })}
          </Radio>
          {jobs.elsewhere.embedding ? (
            <Radio name="local-ai-embed" checked={embed === 'keep'} onChange={() => setEmbed('keep')}>
              {t('localAi.keepEmbeddings', { name: jobs.elsewhere.embedding })}
            </Radio>
          ) : (
            <Radio name="local-ai-embed" checked={embed === 'skip'} onChange={() => setEmbed('skip')}>
              {t('localAi.gemmaSkip')}
            </Radio>
          )}
        </fieldset>
        <fieldset className="flex flex-col gap-2">
          <legend className={`${labelTextClassName} mb-1`}>{t('localAi.ocrTitle')}</legend>
          <p className="text-ink-muted">{t('localAi.ocriaSummary')}</p>
          <pre
            aria-label={t('localAi.ocriaText')}
            tabIndex={0}
            className="max-h-40 overflow-auto whitespace-pre-wrap border border-line bg-bright p-2 text-xs text-ink-soft"
          >
            {ocriaText || t('localAi.loading')}
          </pre>
          <Radio name="local-ai-ocr" checked={ocr === 'ocria'} onChange={() => setOcr('ocria')}>
            {t('localAi.ocriaAccept', { size: size([{ job: 'ocr', id: OCRIA }]) })}
          </Radio>
          <Radio name="local-ai-ocr" checked={ocr === 'tesseract'} onChange={() => setOcr('tesseract')}>
            {t('localAi.useTesseract', { size: size([{ job: 'ocr', id: TESSERACT }]) })}
          </Radio>
          {jobs.elsewhere.ocr && (
            <Radio name="local-ai-ocr" checked={ocr === 'keep'} onChange={() => setOcr('keep')}>
              {t('localAi.keepOcr', { name: jobs.elsewhere.ocr })}
            </Radio>
          )}
        </fieldset>
        <p className={fieldHintClassName}>{t('localAi.notices')}</p>
        {error && <p className="text-madder">{error}</p>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" disabled={busy || embed === null}>
            {t('localAi.download')}
          </Button>
        </div>
      </form>
    )
  }

  if (step === 'confirm') {
    return (
      <div className="flex flex-col gap-3 text-sm">
        <p className="font-medium text-ink">{t('localAi.tesseractTitle')}</p>
        <p className="text-ink-muted">{t('localAi.tesseractQuality')}</p>
        <p className="text-ink-muted">{t('localAi.tesseractSpeed')}</p>
        <p className={fieldHintClassName}>{t('localAi.tesseractLater')}</p>
        {error && <p className="text-madder">{error}</p>}
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            variant="secondary"
            onClick={() => {
              setOcr('ocria')
              setStep('choose')
            }}
          >
            {t('localAi.backToOcria')}
          </Button>
          <Button disabled={busy} onClick={() => void start(undefined, true)}>
            {t('localAi.tesseractAnyway')}
          </Button>
        </div>
      </div>
    )
  }

  const assets = assetsFor(status, chosen)
  const ready = (c: Choice) => status.models.some((m) => m.job === c.job && m.id === c.id && m.ready)
  const done = chosen.every(ready)
  const ocrReady = chosen.filter((c) => c.job === 'ocr').every(ready)
  const failed = assets.some((a) => a.state === 'error')
  return (
    <div className="flex flex-col gap-3 text-sm">
      <ul className="flex flex-col gap-2">
        {assets.map((asset) => (
          <li key={asset.id} className="flex flex-col gap-1">
            <span className="flex justify-between gap-2 text-ink">
              <span>{t(`localAi.asset.${asset.id}` as 'localAi.asset.lit')}</span>
              <span className="text-xs text-ink-soft">
                {asset.state === 'ready'
                  ? t('localAi.ready')
                  : asset.state === 'error'
                    ? t('localAi.failed')
                    : asset.state === 'absent'
                      ? t('localAi.waiting')
                      : `${formatMB(asset.done)} / ${formatMB(asset.size)}`}
              </span>
            </span>
            <progress
              className="h-1.5 w-full appearance-none [&::-moz-progress-bar]:bg-oxblood [&::-webkit-progress-bar]:bg-line [&::-webkit-progress-value]:bg-oxblood"
              max={asset.size}
              value={asset.state === 'ready' ? asset.size : asset.done}
              aria-label={t(`localAi.asset.${asset.id}` as 'localAi.asset.lit')}
            />
            {asset.error && <span className="text-xs text-madder">{asset.error}</span>}
          </li>
        ))}
      </ul>
      <p className="text-ink-muted" role="status">
        {done
          ? t('localAi.done')
          : failed
            ? t('localAi.failedHint')
            : next
              ? ocrReady
                ? t('localAi.embeddingsInBackground')
                : t('localAi.wizardDownloading')
              : t('localAi.downloading')}
      </p>
      {error && <p className="text-madder">{error}</p>}
      <div className="flex justify-end gap-2">
        {failed && (
          <Button variant="secondary" disabled={busy} onClick={() => void start(undefined, true)}>
            {t('common.retry')}
          </Button>
        )}
        {next ? (
          <Button disabled={!ocrReady} onClick={onClose}>
            {next}
          </Button>
        ) : (
          <Button onClick={onClose}>{done ? t('common.close') : t('localAi.continueInBackground')}</Button>
        )}
      </div>
    </div>
  )
}

function Radio({
  name,
  checked,
  onChange,
  children,
}: {
  name: string
  checked: boolean
  onChange: () => void
  children: ReactNode
}) {
  return (
    <label className="flex items-start gap-2 text-ink">
      <input type="radio" name={name} checked={checked} onChange={onChange} className="mt-0.5 accent-oxblood" />
      <span>{children}</span>
    </label>
  )
}

/** The setup in a modal, for the Providers list. Mounted only while open. */
export function LocalAISetupDialog(props: Parameters<typeof LocalAISetup>[0]) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    ref.current?.showModal()
  }, [])
  return (
    <dialog
      ref={ref}
      onClose={props.onClose}
      aria-labelledby="local-ai-title"
      className="m-auto w-full max-w-lg border border-line bg-surface p-5 text-ink backdrop:bg-scrim/40"
    >
      <h2 id="local-ai-title" className="mb-3 font-display text-lg font-semibold text-ink">
        {t('localAi.title')}
      </h2>
      <LocalAISetup {...props} onClose={() => ref.current?.close()} />
    </dialog>
  )
}

/**
 * Download progress on the provider row, for when the setup was closed while
 * downloading. Calls onFinished once nothing is downloading any more, which is
 * when the server has bound what finished.
 */
export function LocalAIRowProgress({ onFinished }: { onFinished: () => void }) {
  const [status, setStatus] = useState<LocalAIStatus | null>(null)
  const wasDownloading = useRef(false)
  const finished = useRef(onFinished)
  useEffect(() => {
    finished.current = onFinished
  })

  useEffect(() => {
    let active = true
    let timer = 0
    async function poll() {
      try {
        const next = await getLocalAIStatus()
        if (!active) return
        setStatus(next)
        const downloading = next.assets.some((a) => a.state === 'downloading')
        if (wasDownloading.current && !downloading) finished.current()
        wasDownloading.current = downloading
        if (downloading) timer = window.setTimeout(() => void poll(), POLL_MS * 2)
      } catch {
        // The row reads fine without it.
      }
    }
    void poll()
    return () => {
      active = false
      window.clearTimeout(timer)
    }
  }, [])

  const downloading = status?.assets.filter((a) => a.state === 'downloading') ?? []
  if (downloading.length === 0) return null
  const done = downloading.reduce((n, a) => n + a.done, 0)
  const total = downloading.reduce((n, a) => n + a.size, 0)
  return (
    <p className="text-xs text-ink-soft" role="status">
      {t('localAi.rowDownloading', { done: formatMB(done), total: formatMB(total) })}
    </p>
  )
}
