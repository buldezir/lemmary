import { ClientResponseError, type RecordModel } from 'pocketbase'
import { t } from '../i18n'
import { pb, pbUrl } from './pb'
import {
  assertionToJSON,
  conditionalMediationAvailable,
  isAbortError,
  passkeyErrorMessage,
  passkeysSupported,
  passkeyUnavailableHint,
  toRequestOptions,
} from './webauthn'

export class AuthRequiredError extends Error {
  constructor() {
    super(t('auth.required'))
    this.name = 'AuthRequiredError'
  }
}

// Honored only in dev builds. Same SETUP_ADMIN_* pair the server bootstrap uses.
function devCredentials() {
  if (!import.meta.env.DEV) {
    return null
  }
  const email = import.meta.env.SETUP_ADMIN_EMAIL
  const password = import.meta.env.SETUP_ADMIN_PASSWORD
  return email && password ? { email, password } : null
}

export async function ensureAuth() {
  if (pb.authStore.isValid) {
    return
  }

  const dev = devCredentials()
  if (!dev) {
    throw new AuthRequiredError()
  }

  try {
    await pb.collection('users').authWithPassword(dev.email, dev.password)
  } catch {
    throw new AuthRequiredError()
  }
}

type HandoffLocation = Pick<Location, 'hash' | 'pathname' | 'search'>
type HandoffHistory = Pick<History, 'replaceState' | 'state'>

export function takeAuthHandoff(location: HandoffLocation, history: HandoffHistory): string | null {
  const match = /^#auth=([\w.-]+)$/.exec(location.hash)
  if (!match) {
    return null
  }
  history.replaceState(history.state, '', location.pathname + location.search)
  return match[1]
}

// Taken while this module loads, before the router reads the URL.
let pendingHandoff = typeof window === 'undefined' ? null : takeAuthHandoff(window.location, window.history)

/**
 * A demo's landing site, or Lemmary for Mac, signs the visitor in and hands the
 * session over in the URL fragment. Only an instance that allows it adopts one:
 * a demo, which has a single account, or one with AUTH_HANDOFF_ENABLED, whose
 * accounts are all its owner's. Elsewhere a link could sign somebody into an
 * account that is not theirs.
 *
 * The server is asked about the handed-over session under its own header, and
 * only its yes replaces the one this browser has: a link with a made-up token
 * must not sign anybody out.
 */
export async function adoptAuthHandoff(allowed: boolean, token = pendingHandoff) {
  pendingHandoff = null
  if (!token || !allowed) {
    return
  }
  try {
    await pb.collection('users').authRefresh({ headers: { Authorization: token } })
  } catch {
    // Keeps the session there was, if any.
  }
}

export type OAuthProvider = {
  name: string
  displayName: string
}

export type LoginMethods = {
  /** Whether the users collection still accepts identity + password sign-in. */
  password: boolean
  /** OAuth2 providers enabled on the users collection, in PocketBase order. */
  oauth: OAuthProvider[]
  /** Whether the server can and should offer passkey sign-in. */
  passkey: boolean
}

const fallbackLoginMethods: LoginMethods = { password: true, oauth: [], passkey: false }

/**
 * Read here rather than from useAppMeta: that hook resolves once per RootLayout
 * mount, which does not remount on sign-out, so a user who enrolled and then
 * signed out would see a stale answer.
 *
 * Raw fetch: apiClient imports ensureAuth from this module.
 */
async function getPasskeyOffered(): Promise<boolean> {
  try {
    const response = await fetch(`${pbUrl}/api/app/meta`)
    if (!response.ok) {
      return false
    }
    const data = (await response.json()) as { passkeys?: boolean }
    return data.passkeys === true
  } catch {
    return false
  }
}

/**
 * The endpoint is public, which is what lets this resolve before any session
 * exists. Never throws: an unreachable server falls back to the password form
 * rather than a login screen with no way in.
 */
export async function getLoginMethods(): Promise<LoginMethods> {
  const [methods, passkey] = await Promise.all([
    pb
      .collection('users')
      .listAuthMethods()
      .catch(() => null),
    getPasskeyOffered(),
  ])
  if (!methods) {
    return { ...fallbackLoginMethods, passkey }
  }

  const oauth = methods.oauth2.enabled
    ? methods.oauth2.providers.map((provider) => ({
        name: provider.name,
        displayName: provider.displayName || provider.name,
      }))
    : []

  return {
    // Hiding the password form is only safe while another method can take over;
    // with nothing left it would be a login screen with no controls at all.
    password: methods.password.enabled || (oauth.length === 0 && !passkey),
    oauth,
    passkey,
  }
}

const oauthPopupName = 'lemmary-oauth2-login'
const oauthPopupFeatures = 'width=600,height=720,menubar=no,toolbar=no,resizable'

/**
 * Opened up front, inside the click handler's task: the SDK opens its own popup
 * only after two awaits, which browsers block as unrequested.
 */
function openOAuthPopup(): Window | null {
  if (typeof window === 'undefined' || !window.open) {
    return null
  }
  return window.open('', oauthPopupName, oauthPopupFeatures)
}

/**
 * Rejects once the user closes the popup without finishing, since the SDK's
 * promise would otherwise stay pending forever and leave the button spinning.
 */
function watchOAuthPopup(popup: Window | null) {
  let poll = 0
  let grace = 0
  const closed = new Promise<never>((_, reject) => {
    if (!popup) {
      return // no handle to watch; the SDK promise is the only outcome
    }
    poll = window.setInterval(() => {
      if (!popup.closed) {
        return
      }
      window.clearInterval(poll)
      // The redirect page can close itself on success, so let an in-flight
      // token exchange finish before calling this a cancellation.
      grace = window.setTimeout(() => reject(new Error(t('auth.signInCancelled'))), 2000)
    }, 400)
  })
  return {
    closed,
    stop() {
      window.clearInterval(poll)
      window.clearTimeout(grace)
    },
  }
}

/**
 * PocketBase reports every sign-in failure past the token exchange as a bare
 * "Failed to authenticate.". Here that is nearly always a first-time OAuth2
 * account: the users collection has no create rule, so OAuth2 matches existing
 * accounts by email but cannot mint new ones.
 */
function oauthErrorMessage(err: unknown): string {
  if (err instanceof ClientResponseError && err.message === 'Failed to authenticate.') {
    return t('auth.oauthNewAccount')
  }
  if (err instanceof Error && err.message) {
    return err.message
  }
  return t('auth.signInFailed')
}

export async function loginWithOAuth2(provider: string) {
  clearMeCache()
  const popup = openOAuthPopup()
  const watcher = watchOAuthPopup(popup)

  try {
    await Promise.race([
      pb.collection('users').authWithOAuth2({
        provider,
        urlCallback: (url) => {
          if (popup && !popup.closed) {
            popup.location.href = url
            return
          }
          window.open(url, oauthPopupName, oauthPopupFeatures)
        },
      }),
      watcher.closed,
    ])
  } catch (err) {
    throw new Error(oauthErrorMessage(err), { cause: err })
  } finally {
    watcher.stop()
    popup?.close()
  }
}

export async function loginWithPassword(email: string, password: string) {
  clearMeCache()
  let rejected: ClientResponseError
  try {
    await pb.collection('users').authWithPassword(email, password)
    return
  } catch (err) {
    // Only an auth rejection falls through to the superuser path (legacy
    // installs / PocketBase admin accounts). Network and server errors surface
    // directly instead of triggering a second doomed attempt.
    if (!(err instanceof ClientResponseError) || err.status !== 400) {
      throw err
    }
    rejected = err
  }

  try {
    await pb.collection('_superusers').authWithPassword(email, password)
  } catch (err) {
    // A managed instance refuses superuser sign-in outright, so a wrong
    // password there must read as one rather than as a refused feature.
    throw err instanceof ClientResponseError && err.status === 403 ? rejected : err
  }
  const response = await fetch(`${pbUrl}/api/app/ensure-user`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: pb.authStore.token,
    },
    body: JSON.stringify({ password }),
  })
  const data = (await response.json()) as { detail?: string }
  if (!response.ok) {
    pb.authStore.clear()
    throw new Error(data.detail ?? t('auth.pairedUserFailed'))
  }
  // App sessions must be users-collection so documents.user relations validate.
  await pb.collection('users').authWithPassword(email, password)
}

type PasskeyBeginResponse = { session_id: string; options: unknown }
type PasskeyAuthResponse = { token: string; record: RecordModel }

/**
 * Raw fetch rather than apiFetch, like `ensure-user` and `getMe` below:
 * apiClient.ts imports ensureAuth from this module, so importing it back would
 * close a cycle.
 */
async function postPasskeyPublic<T>(path: string, body: unknown, fallback: string): Promise<T> {
  const response = await fetch(`${pbUrl}${path}`, {
    method: 'POST',
    // The Content-Type matters on the server side: PocketBase's BindBody only
    // decodes (and, crucially, rewinds) a body that declares itself as JSON.
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  const data = (await response.json().catch(() => null)) as (T & { detail?: string }) | null
  if (!response.ok) {
    throw new Error(data?.detail ?? fallback)
  }
  if (data === null) {
    throw new Error(fallback)
  }
  return data
}

function beginPasskeyLogin() {
  return postPasskeyPublic<PasskeyBeginResponse>(
    '/api/app/passkeys/login/begin',
    {},
    t('auth.passkeyStartFailed'),
  )
}

/**
 * pb.authStore.save is what authWithPassword does internally, so the gate, the
 * meCache invalidation and every later request behave identically however the
 * session was created.
 */
async function finishPasskeyLogin(sessionId: string, credential: Credential) {
  const data = await postPasskeyPublic<PasskeyAuthResponse>(
    '/api/app/passkeys/login/finish',
    { session_id: sessionId, credential: assertionToJSON(credential) },
    t('webauthn.signInFailed'),
  )
  clearMeCache()
  pb.authStore.save(data.token, data.record)
}

/**
 * Usernameless: the authenticator picks the account, so nothing is typed and no
 * email is sent to the server first.
 */
export async function loginWithPasskey() {
  if (!passkeysSupported()) {
    throw new Error(passkeyUnavailableHint())
  }
  const begin = await beginPasskeyLogin()

  let credential: Credential | null
  try {
    credential = await navigator.credentials.get({ publicKey: toRequestOptions(begin.options) })
  } catch (err) {
    // An abort is ours, so it is rethrown for the caller to swallow rather than
    // being turned into a message.
    if (isAbortError(err)) {
      throw err
    }
    throw new Error(passkeyErrorMessage(err, 'login'), { cause: err })
  }
  if (!credential) {
    throw new Error(t('auth.noPasskeySelected'))
  }
  await finishPasskeyLogin(begin.session_id, credential)
}

export type ConditionalPasskeyLogin = {
  /**
   * Cancels the outstanding request and resolves once the browser has released
   * it. Must be awaited before any other credentials.get() call.
   */
  cancel: () => Promise<void>
}

/**
 * Arms the browser's autofill so a passkey can be offered from the email field.
 * Returns null silently when it cannot: a background offer nobody asked for
 * must not put an error on the login screen, so onError fires only for a
 * failure after a credential was picked.
 */
export async function startConditionalPasskeyLogin(handlers: {
  onSuccess: () => void
  onError: (message: string) => void
}): Promise<ConditionalPasskeyLogin | null> {
  if (!(await conditionalMediationAvailable())) {
    return null
  }
  let begin: PasskeyBeginResponse
  try {
    begin = await beginPasskeyLogin()
  } catch {
    return null
  }

  const controller = new AbortController()
  const settled = (async () => {
    try {
      const credential = await navigator.credentials.get({
        publicKey: toRequestOptions(begin.options),
        mediation: 'conditional',
        signal: controller.signal,
      })
      if (!credential) {
        return
      }
      await finishPasskeyLogin(begin.session_id, credential)
      handlers.onSuccess()
    } catch (err) {
      if (isAbortError(err)) {
        return
      }
      handlers.onError(passkeyErrorMessage(err, 'login'))
    }
  })()

  return {
    async cancel() {
      controller.abort()
      // Awaiting is load-bearing: a second credentials.get() rejects while one
      // is outstanding, and abort() alone does not guarantee the browser has
      // let go. The promise never rejects, every path above is caught.
      await settled
    },
  }
}

export type MeInfo = {
  email: string
  is_admin: boolean
}

let meCache: MeInfo | null = null

export function clearMeCache() {
  meCache = null
}

pb.authStore.onChange(() => {
  meCache = null
})

export async function getMe(): Promise<MeInfo> {
  await ensureAuth()
  if (meCache) {
    return meCache
  }

  const response = await fetch(`${pbUrl}/api/app/me`, {
    headers: { Authorization: pb.authStore.token },
  })
  const data = (await response.json()) as MeInfo & { detail?: string }
  if (!response.ok) {
    throw new Error(data.detail ?? t('auth.accountInfoFailed'))
  }
  meCache = {
    email: typeof data.email === 'string' ? data.email : '',
    is_admin: Boolean(data.is_admin),
  }
  return meCache
}

/** True when the current users session is a paired admin (or rare superuser JWT). */
export async function isAdmin() {
  if (!pb.authStore.isValid) {
    return false
  }
  try {
    return (await getMe()).is_admin
  } catch {
    return false
  }
}

/**
 * Changing the password rotates the account's token key, which ends every
 * session and revokes every agent and Paperless-ngx token, this tab's own
 * session included, so the tab signs straight back in with the new password.
 */
export async function changePassword(oldPassword: string, password: string) {
  const record = pb.authStore.record
  if (!record) {
    throw new AuthRequiredError()
  }
  try {
    await pb.collection('users').update(record.id, { oldPassword, password, passwordConfirm: password })
  } catch (err) {
    const fields = err instanceof ClientResponseError ? err.response?.data : undefined
    if (fields?.oldPassword) {
      throw new Error(t('account.passwordWrong'), { cause: err })
    }
    if (fields?.password) {
      throw new Error(t('account.passwordRejected'), { cause: err })
    }
    throw new Error(t('account.passwordFailed'), { cause: err })
  }
  await loginWithPassword(record.email, password)
}

export function logout() {
  clearMeCache()
  pb.authStore.clear()
}

/**
 * The auth store keeps the record from sign-in. Re-read so a preference the
 * account saved on another device applies here too. Never throws: a stale
 * preference is no reason to hold the app back.
 */
export async function refreshAuthRecord() {
  const record = pb.authStore.record
  if (!record) {
    return
  }
  try {
    const fresh = await pb.collection('users').getOne(record.id, { requestKey: null })
    // Merged, not replaced: a plain read leaves out the email unless the account
    // made it visible, and the sign-in copy has it.
    pb.authStore.save(pb.authStore.token, { ...record, ...fresh })
  } catch {
    // Keeps the sign-in copy.
  }
}

export function getUserDisplayName() {
  const record = pb.authStore.record
  if (!record) {
    return ''
  }

  const name = typeof record.name === 'string' ? record.name.trim() : ''
  const email = typeof record.email === 'string' ? record.email.trim() : ''
  return name || email
}
