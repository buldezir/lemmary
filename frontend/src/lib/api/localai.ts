import { t } from '../../i18n'
import { apiFetch } from '../apiClient'

/** Mirrors localai.Job: what an installed model does. */
export type LocalAIJob = 'ocr' | 'embed'
export type LocalAILicence = 'gemma' | 'ocria'

export type LocalAIAsset = {
  id: string
  licence?: LocalAILicence
  size: number
  state: 'absent' | 'downloading' | 'ready' | 'error'
  done: number
  error?: string
}

export type LocalAIModel = {
  job: LocalAIJob
  id: string
  assets: string[]
  licences: LocalAILicence[]
  ready: boolean
}

export type LocalAIStatus = {
  assets: LocalAIAsset[]
  models: LocalAIModel[]
  licences: { id: LocalAILicence; version: string; url: string; accepted: boolean }[]
}

/**
 * What OCR and embeddings are bound to today: the model on this provider, or
 * the alias of another provider, which the setup then offers to keep.
 */
export type LocalJobs = {
  here: { ocr: string; embedding: string }
  elsewhere: { ocr: string; embedding: string }
}

export const NO_JOBS: LocalJobs = { here: { ocr: '', embedding: '' }, elsewhere: { ocr: '', embedding: '' } }

/** One model the setup installs and binds. */
export type LocalChoice = { job: LocalAIJob; id: string }

export const EMBEDDING_MODEL = 'embeddinggemma-300m'
export const TESSERACT = 'tesseract'
export const OCRIA = 'ocria-nano'

export function getLocalAIStatus() {
  return apiFetch<LocalAIStatus>('/api/app/local-ai/status', {
    fallbackError: t('localAi.loadFailed'),
  })
}

export async function getOCRiaLicenceText() {
  const data = await apiFetch<{ text: string }>('/api/app/local-ai/licences/ocria', {
    fallbackError: t('localAi.loadFailed'),
  })
  return data.text
}

export function acceptLocalAILicence(licence: LocalAILicence) {
  return apiFetch<LocalAIStatus>('/api/app/local-ai/accept', {
    method: 'POST',
    body: { licence },
    fallbackError: t('localAi.acceptFailed'),
  })
}

/** Starts the downloads; the job is bound on the server once they verify. */
export function installLocalAIModel(providerId: string, job: LocalAIJob, model: string) {
  return apiFetch<LocalAIStatus>('/api/app/local-ai/install', {
    method: 'POST',
    body: { provider_id: providerId, job, model },
    fallbackError: t('localAi.installFailed'),
  })
}

/** The assets a set of models runs on, each once, in status order. */
export function assetsFor(status: LocalAIStatus, models: { job: LocalAIJob; id: string }[]) {
  const ids = new Set(
    models.flatMap(
      (want) => status.models.find((m) => m.job === want.job && m.id === want.id)?.assets ?? [],
    ),
  )
  return status.assets.filter((asset) => ids.has(asset.id))
}

/** How a model id reads in a sentence. */
export function localModelName(id: string) {
  return { [TESSERACT]: 'Tesseract', [OCRIA]: 'OCRia-nano', [EMBEDDING_MODEL]: 'EmbeddingGemma-300M' }[id] ?? id
}

/** Whole megabytes, but never 0 for something that is not empty. */
export function formatMB(bytes: number) {
  return `${bytes > 0 ? Math.max(1, Math.round(bytes / 1e6)) : 0} MB`
}
