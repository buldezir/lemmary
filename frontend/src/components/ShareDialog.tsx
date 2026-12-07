import { Link } from '@tanstack/react-router'
import { listLibraryShares, type LibraryShare } from '../lib/api/libraryShares'
import { useCallback, useEffect, useRef, useState } from 'react'
import {
  listDocumentShares,
  listShareRecipients,
  revokeDocumentShare,
  shareDocument,
  type DirectoryUser,
  type ShareRecord,
} from '../lib/api/shares'
import { t } from '../i18n'
import { listUsers } from '../lib/api/users'
import { useAsync } from '../hooks/useAsync'
import { Combobox } from './Combobox'
import { Button } from './ui'

function label(user: Pick<DirectoryUser, 'email' | 'name'>): string {
  return user.name ? `${user.name} (${user.email})` : user.email
}

/**
 * Who else reads this document: its owner, for a reader, or its readers, for
 * the owner. `version` reloads it after the dialog changed the list.
 */
export function ShareSummary({
  documentId,
  ownerId,
  owned,
  version,
}: {
  documentId: string
  ownerId: string
  owned: boolean
  version: number
}) {
  const { data } = useAsync(async () => {
    const users = new Map((await listUsers()).map((user) => [user.id, user]))
    const name = (id: string) => {
      const user = users.get(id)
      return user ? label(user) : t('shareDialog.anUnknownAccount')
    }
    if (!owned) {
      return t('shareDialog.sharedWithYouBy', { name: name(ownerId) })
    }
    const [shares, library] = await Promise.all([listDocumentShares(documentId), listLibraryShares(ownerId)])
    const readers = [...new Set([...shares.map((share) => share.user), ...library.map((share) => share.recipient)])]
    return readers.length > 0
      ? t('shareDialog.sharedWith', { names: readers.map(name).join(', ') })
      : ''
  }, [documentId, ownerId, owned, version])

  return data ? <p className="text-sm text-ink-soft">{data}</p> : null
}

/**
 * Read-only sharing for one document. Everything here is the owner's: a reader
 * never sees this, because they cannot grant or revoke anything.
 */
export function ShareDialog({
  documentId,
  open,
  onClose,
}: {
  documentId: string
  open: boolean
  onClose: () => void
}) {
  const ref = useRef<HTMLDialogElement>(null)
  const [users, setUsers] = useState<DirectoryUser[]>([])
  const [library, setLibrary] = useState<LibraryShare[]>([])
  const [shares, setShares] = useState<ShareRecord[]>([])
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const reload = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [accounts, current, inherited] = await Promise.all([listShareRecipients(), listDocumentShares(documentId), listLibraryShares()])
      setLibrary(inherited)
      setUsers(accounts)
      setShares(current)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('shareDialog.loadFailed'))
    } finally {
      setLoading(false)
    }
  }, [documentId])

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (!open) {
      dialog.close()
      return
    }
    dialog.showModal()
    let cancelled = false
    void Promise.resolve().then(() => {
      if (!cancelled) void reload()
    })
    return () => {
      cancelled = true
    }
  }, [open, reload])

  const sharedWith = new Set([...shares.map((share) => share.user), ...library.map((share) => share.recipient)])
  const available = users.filter((user) => !sharedWith.has(user.id))
  const byID = new Map(users.map((user) => [user.id, user]))

  async function run(action: () => Promise<void>) {
    setBusy(true)
    setError('')
    try {
      await action()
      await reload()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('shareDialog.changeFailed'))
      setBusy(false)
      return
    }
    setBusy(false)
  }

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      className="m-auto w-full max-w-md border border-line bg-surface p-5 text-ink backdrop:bg-scrim/40"
    >
      <h2 className="font-display text-lg font-semibold text-ink">{t('shareDialog.title')}</h2>
      <p className="mt-1 text-sm text-ink-soft">
        {t('shareDialog.description')}
      </p>

      {loading && <p className="mt-4 text-sm text-ink-soft">{t('shareDialog.loading')}</p>}
      {error && <p className="mt-4 text-sm text-madder">{error}</p>}

      {!loading && (
        <div className="mt-4 flex flex-col gap-3">
          <Combobox
            value=""
            options={available.map((user) => ({ value: user.id, label: label(user) }))}
            placeholder={
              available.length > 0 ? t('shareDialog.addAccount') : t('shareDialog.noOtherAccounts')
            }
            ariaLabel={t('shareDialog.shareWith')}
            bgClassName="bg-surface"
            disabled={busy || available.length === 0}
            onChange={(userId) => void run(() => shareDocument(documentId, userId))}
          />

          {library.length > 0 && (
            <div className="text-sm text-ink-soft">
              <Link to="/account/sharing" className="underline">{t('librarySharing.manage')}</Link>
              <ul>
                {library.map((grant) => {
                  const who = byID.get(grant.recipient)
                  return (
                    <li key={grant.id}>
                      {who ? label(who) : t('shareDialog.unknownAccount')} — {t('librarySharing.inherited')}
                    </li>
                  )
                })}
              </ul>
            </div>
          )}
          {shares.length === 0 && library.length === 0 ? (
            <p className="text-sm text-ink-soft">{t('shareDialog.notShared')}</p>
          ) : (
            <ul className="flex flex-col gap-1">
              {shares.map((share) => {
                const who = byID.get(share.user)
                return (
                  <li
                    key={share.id}
                    className="flex items-center justify-between gap-2 border border-line px-2 py-1.5 text-sm"
                  >
                    <span className="truncate">
                      {who ? label(who) : t('shareDialog.unknownAccount')}
                    </span>
                    <Button
                      variant="secondary"
                      size="xs"
                      disabled={busy}
                      onClick={() => void run(() => revokeDocumentShare(share.id))}
                    >
                      {t('common.remove')}
                    </Button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      )}

      <div className="mt-5 flex justify-end">
        <Button onClick={onClose}>{t('shareDialog.done')}</Button>
      </div>
    </dialog>
  )
}
