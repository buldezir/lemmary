import { type SubmitEvent, useId, useState } from 'react'

import {
  createAIProvider,
  defaultCatalog,
  deleteAIProvider,
  isBuiltInProvider,
  MODEL_CATALOGS,
  requiresAPIKey,
  requiresSignIn,
  sdkAliasDefault,
  sdkLabel,
  updateAIProvider,
  providerDocs,
  keylessProviderHint,
  SDK_DEFAULT_BASE,
  SDK_OPTIONS,
  type AIProvider,
  type ProviderSDK,
} from '../../lib/api/providers'
import { docsUrl, t, tNode } from '../../i18n'
import { ChatGPTSignIn } from '../ChatGPTSignIn'
import { type LocalJobs } from '../../lib/api/localai'
import { LocalAIRowProgress, LocalAISetupDialog } from '../LocalAISetup'
import { ResultNotice } from './SettingsFeedback'
import { Combobox } from '../Combobox'
import {
  Button,
  DocsLink,
  inputClassName,
  labelClassName,
  fieldHintClassName,
  labelTextClassName,
  sectionClassName,
  sectionTitleClassName,
} from '../ui'

type ProviderDraft = {
  sdk: ProviderSDK
  alias: string
  base_url: string
  api_key: string
  catalog: string
}

function emptyDraft(sdk: ProviderSDK = 'openai'): ProviderDraft {
  return { sdk, alias: '', base_url: SDK_DEFAULT_BASE[sdk], api_key: '', catalog: defaultCatalog(sdk) }
}

/**
 * The add/edit form is a form of its own, saved against the providers API
 * rather than the settings record, so it reports its own result.
 */
const catalogOptions = [
  { value: '', label: t('providersBlock.noCatalog') },
  ...MODEL_CATALOGS.map((id) => ({ value: id, label: id })),
]

/** The saved OCR and embedding bindings, which say what a built-in row is used for. */
export type LocalBindings = {
  ocr_provider_id: string
  ocr_model: string
  embedding_provider_id: string
  embedding_model: string
}

export function ProvidersBlock({
  providers,
  onChanged,
  bindings,
  onBindingsChanged,
}: {
  providers: AIProvider[]
  /** Re-reads the list after a create, update, delete or sign-in. */
  onChanged: () => void | Promise<unknown>
  bindings: LocalBindings
  /** Re-reads the bindings, which the Lemmary Engine setup changes on the server. */
  onBindingsChanged: () => void | Promise<unknown>
}) {
  const [error, onError] = useState('')
  // The built-in row whose setup is open, and whether it opened from Manage.
  const [setup, setSetup] = useState<{ provider: AIProvider; manage: boolean } | null>(null)
  // Remounts the rows' progress lines when the setup closes mid-download.
  const [setupClosed, setSetupClosed] = useState(0)
  const [success, onSuccess] = useState('')
  const [draft, setDraft] = useState<ProviderDraft>(emptyDraft())
  const [editingId, setEditingId] = useState<string | null>(null)
  const [showAdd, setShowAdd] = useState(false)
  const sdkId = useId()
  const catalogId = useId()
  const docs = providerDocs(draft.sdk)
  const engineTaken = providers.some((item) => isBuiltInProvider(item.sdk) && item.id !== editingId)
  const sdkOptions = SDK_OPTIONS.filter((option) => !engineTaken || !isBuiltInProvider(option.value))
  const docsLink = (
    <DocsLink href={docs.href}>{t('providersBlock.readGuide', { label: docs.label })}</DocsLink>
  )

  async function onSaveProvider(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    try {
      onError('')
      onSuccess('')
      if (editingId) {
        await updateAIProvider(editingId, {
          sdk: draft.sdk,
          alias: draft.alias.trim(),
          base_url: draft.base_url.trim(),
          catalog: draft.catalog,
          ...(draft.api_key.trim() ? { api_key: draft.api_key.trim() } : {}),
        })
      } else {
        const created = await createAIProvider({
          sdk: draft.sdk,
          alias: draft.alias.trim() || sdkAliasDefault(draft.sdk),
          base_url: draft.base_url.trim(),
          api_key: draft.api_key.trim(),
          catalog: draft.catalog,
        })
        if (isBuiltInProvider(created.sdk)) setSetup({ provider: created, manage: false })
      }
      await onChanged()
      setDraft(emptyDraft())
      setEditingId(null)
      setShowAdd(false)
      onSuccess(t('providersBlock.saved'))
    } catch (err) {
      onError(err instanceof Error ? err.message : t('providersBlock.saveFailed'))
    }
  }

  async function onDeleteProvider(item: AIProvider) {
    if (!window.confirm(t('providersBlock.deleteConfirm', { name: item.alias }))) return
    try {
      onError('')
      onSuccess('')
      await deleteAIProvider(item.id)
      await onChanged()
      onSuccess(t('providersBlock.deleted'))
    } catch (err) {
      onError(err instanceof Error ? err.message : t('providersBlock.deleteFailed'))
    }
  }

  const form = (
    <form className="grid gap-3 sm:grid-cols-2" onSubmit={onSaveProvider}>
      <div className={labelClassName}>
        <label htmlFor={sdkId} className={labelTextClassName}>
          SDK
        </label>
        <Combobox
          id={sdkId}
          value={draft.sdk}
          options={sdkOptions}
          onChange={(next) => {
            const sdk = next as ProviderSDK
            setDraft((current) => ({
              ...current,
              sdk,
              base_url:
                current.base_url === SDK_DEFAULT_BASE[current.sdk]
                  ? SDK_DEFAULT_BASE[sdk]
                  : current.base_url,
              catalog:
                current.catalog === defaultCatalog(current.sdk)
                  ? defaultCatalog(sdk)
                  : current.catalog,
              // The key field is about to disappear; a value typed before
              // the switch would otherwise be posted invisibly.
              api_key: requiresAPIKey(sdk) ? current.api_key : '',
            }))
          }}
        />
      </div>
      <label className={labelClassName}>
        <span className={labelTextClassName}>{t('providersBlock.alias')}</span>
        <input
          className={inputClassName}
          autoFocus
          value={draft.alias}
          placeholder={sdkAliasDefault(draft.sdk)}
          onChange={(event) => setDraft((current) => ({ ...current, alias: event.target.value }))}
        />
      </label>
      {!isBuiltInProvider(draft.sdk) && (
        <div className={labelClassName}>
          <label htmlFor={catalogId} className={labelTextClassName}>
            {t('providersBlock.catalog')}
          </label>
          <Combobox
            id={catalogId}
            value={draft.catalog}
            options={catalogOptions}
            onChange={(next) => setDraft((current) => ({ ...current, catalog: next }))}
          />
        </div>
      )}
      {draft.sdk !== 'google_vision' && !isBuiltInProvider(draft.sdk) && (
        <label className={`${labelClassName} sm:col-span-2`}>
          <span className={labelTextClassName}>{t('providersBlock.baseUrl')}</span>
          <input
            className={inputClassName}
            value={draft.base_url}
            onChange={(event) =>
              setDraft((current) => ({ ...current, base_url: event.target.value }))
            }
          />
        </label>
      )}
      {requiresAPIKey(draft.sdk) ? (
        <label className={`${labelClassName} sm:col-span-2`}>
          <span className={labelTextClassName}>
            {editingId ? t('providersBlock.apiKeyKeep') : t('providersBlock.apiKey')}
          </span>
          <input
            type="password"
            autoComplete="off"
            className={inputClassName}
            value={draft.api_key}
            required={!editingId}
            onChange={(event) =>
              setDraft((current) => ({ ...current, api_key: event.target.value }))
            }
          />
          <span className={fieldHintClassName}>{docsLink}</span>
        </label>
      ) : requiresSignIn(draft.sdk) ? (
        <p className={`${fieldHintClassName} sm:col-span-2`}>
          {tNode('providersBlock.signInHint', { link: docsLink })}
        </p>
      ) : (
        <p className={`${fieldHintClassName} sm:col-span-2`}>
          {keylessProviderHint(draft.sdk)} {docsLink}
        </p>
      )}
      <div className="flex gap-2 sm:col-span-2">
        <Button type="submit" size="sm">
          {editingId ? t('providersBlock.update') : t('providersBlock.save')}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            setShowAdd(false)
            setEditingId(null)
          }}
        >
          {t('common.cancel')}
        </Button>
      </div>
    </form>
  )

  return (
    <section className={`${sectionClassName} mb-5`}>
      <h2 className={sectionTitleClassName}>{t('providersBlock.title')}</h2>
      <p className={`${fieldHintClassName} mb-4`}>
        {tNode('providersBlock.intro', {
          providersLink: (
            <DocsLink href={docsUrl('ai_providers.html')}>
              {t('providersBlock.providersLink')}
            </DocsLink>
          ),
          guidedLink: (
            <DocsLink href={docsUrl('guided_ai_setup.html')}>
              {t('providersBlock.guidedLink')}
            </DocsLink>
          ),
        })}
      </p>
      <ul className="mb-4 flex flex-col gap-2">
        {providers.length === 0 && (
          <li className="text-sm text-ink-soft">{t('providersBlock.empty')}</li>
        )}
        {providers.map((item) =>
          showAdd && editingId === item.id ? (
            <li key={item.id} className="rounded-xs border border-line-strong bg-bright p-3">
              {form}
            </li>
          ) : (
            <li
              key={item.id}
              className="flex flex-wrap items-center justify-between gap-2 rounded-xs border border-line bg-bright px-3 py-2"
            >
              <div>
                <p className="text-sm font-medium text-ink">{item.alias}</p>
                <p className="text-xs text-ink-soft">
                  {sdkLabel(item.sdk)}
                  {item.base_url ? ` · ${item.base_url}` : ''}
                  {' · '}
                  {isBuiltInProvider(item.sdk)
                    ? localStatus(item, bindings)
                    : requiresSignIn(item.sdk)
                      ? item.signed_in
                        ? t('providersBlock.signedIn')
                        : t('providersBlock.notSignedIn')
                      : requiresAPIKey(item.sdk)
                        ? item.api_key_set
                          ? t('providersBlock.keySet')
                          : t('providersBlock.missingKey')
                        : t('providersBlock.noKeyNeeded')}
                </p>
                {isBuiltInProvider(item.sdk) && (
                  <LocalAIRowProgress key={setupClosed} onFinished={() => void onBindingsChanged()} />
                )}
                {/* On the saved row rather than in the add form: the flow needs a
                    provider id to store the token against. */}
                {requiresSignIn(item.sdk) && <ChatGPTSignIn provider={item} onChange={onChanged} />}
              </div>
              <div className="flex gap-2">
                {isBuiltInProvider(item.sdk) && (
                  <Button
                    variant="secondary"
                    size="xs"
                    onClick={() => setSetup({ provider: item, manage: true })}
                  >
                    {t('providersBlock.manage')}
                  </Button>
                )}
                <Button
                  variant="secondary"
                  size="xs"
                  onClick={() => {
                    setEditingId(item.id)
                    setShowAdd(true)
                    setDraft({
                      sdk: item.sdk,
                      alias: item.alias,
                      base_url: item.base_url,
                      api_key: '',
                      catalog: item.catalog ?? defaultCatalog(item.sdk),
                    })
                  }}
                >
                  {t('common.edit')}
                </Button>
                <Button
                  variant="danger"
                  size="xs"
                  onClick={() => void onDeleteProvider(item)}
                >
                  {t('common.delete')}
                </Button>
              </div>
            </li>
          ),
        )}
      </ul>
      {!showAdd || editingId ? (
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            setEditingId(null)
            setDraft(emptyDraft())
            setShowAdd(true)
          }}
        >
          {t('providersBlock.add')}
        </Button>
      ) : (
        form
      )}
      <ResultNotice className="mt-3 empty:mt-0" error={error} success={success} />
      {setup && (
        <LocalAISetupDialog
          provider={setup.provider}
          manage={setup.manage}
          jobs={localJobs(providers, bindings, setup.provider.id)}
          onClose={() => {
            setSetup(null)
            setSetupClosed((n) => n + 1)
            void onBindingsChanged()
          }}
        />
      )}
    </section>
  )
}

/**
 * What a built-in row is used for. Bound to nothing reads as needing setup:
 * a new row whose setup was closed early, and a row the sidecar migration
 * unbound, both land there.
 */
function localStatus(item: AIProvider, bindings: LocalBindings) {
  const ocr = bindings.ocr_provider_id === item.id ? bindings.ocr_model : ''
  const embedding = bindings.embedding_provider_id === item.id ? bindings.embedding_model : ''
  if (!ocr && !embedding) return `${t('providersBlock.builtIn')} · ${t('providersBlock.setupRequired')}`
  return `${t('providersBlock.builtIn')} · ${t('providersBlock.localJobs', {
    ocr: ocr || t('providersBlock.localUnused'),
    embedding: embedding || t('providersBlock.localUnused'),
  })}`
}

function localJobs(providers: AIProvider[], bindings: LocalBindings, id: string): LocalJobs {
  const alias = (bound: string) =>
    bound && bound !== id ? (providers.find((item) => item.id === bound)?.alias ?? '') : ''
  return {
    here: {
      ocr: bindings.ocr_provider_id === id ? bindings.ocr_model : '',
      embedding: bindings.embedding_provider_id === id ? bindings.embedding_model : '',
    },
    elsewhere: { ocr: alias(bindings.ocr_provider_id), embedding: alias(bindings.embedding_provider_id) },
  }
}
