import { ClientResponseError } from 'pocketbase'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const signIn = vi.hoisted(() => vi.fn())
const refresh = vi.hoisted(() => vi.fn())
const save = vi.hoisted(() => vi.fn())
const clear = vi.hoisted(() => vi.fn())
const update = vi.hoisted(() => vi.fn())

vi.mock('./pb', () => ({
  pb: {
    collection: (name: string) => ({
      authWithPassword: (email: string, password: string) => signIn(name, email, password),
      authRefresh: (options?: unknown) => refresh(name, options),
      update: (id: string, body: unknown) => update(name, id, body),
    }),
    authStore: {
      token: '',
      record: { id: 'user1', email: 'user@example.test' },
      save,
      clear,
      onChange: () => {},
    },
  },
  pbUrl: '',
}))

import { adoptAuthHandoff, changePassword, loginWithPassword, takeAuthHandoff } from './auth'

function rejection(status: number) {
  return new ClientResponseError({ status, response: { message: `status ${status}` } })
}

describe('loginWithPassword', () => {
  beforeEach(() => {
    signIn.mockReset()
  })

  it('reports a wrong password, not the refused superuser fallback, on a managed instance', async () => {
    const wrongPassword = rejection(400)
    signIn.mockImplementation((collection: string) =>
      Promise.reject(collection === 'users' ? wrongPassword : rejection(403)),
    )

    await expect(loginWithPassword('admin@example.test', 'nope')).rejects.toBe(wrongPassword)
  })

  it('reports the superuser answer on an install that allows the fallback', async () => {
    const superuserAnswer = rejection(400)
    signIn.mockImplementation((collection: string) =>
      Promise.reject(collection === 'users' ? rejection(400) : superuserAnswer),
    )

    await expect(loginWithPassword('admin@example.test', 'nope')).rejects.toBe(superuserAnswer)
  })
})

describe('takeAuthHandoff', () => {
  function at(hash: string) {
    const history = { state: { key: 'k' }, replaceState: vi.fn() }
    return { location: { hash, pathname: '/documents', search: '?tag=x' }, history }
  }

  it('takes the session out of the fragment and the address bar', () => {
    const { location, history } = at('#auth=eyJh.eyJi-c_d.sig')

    expect(takeAuthHandoff(location, history)).toBe('eyJh.eyJi-c_d.sig')
    expect(history.replaceState).toHaveBeenCalledWith({ key: 'k' }, '', '/documents?tag=x')
  })

  it('leaves any other fragment alone', () => {
    for (const hash of ['', '#section', '#auth=', '#auth=a%20b', '#auth=a&next=/']) {
      const { location, history } = at(hash)
      expect(takeAuthHandoff(location, history)).toBeNull()
      expect(history.replaceState).not.toHaveBeenCalled()
    }
  })
})

describe('adoptAuthHandoff', () => {
  beforeEach(() => {
    refresh.mockReset()
    save.mockReset()
    clear.mockReset()
  })

  it('signs a demo in with the handed-over session, which the SDK keeps once the server takes it', async () => {
    refresh.mockResolvedValue({})

    await adoptAuthHandoff(true, 'token')

    expect(refresh).toHaveBeenCalledWith('users', { headers: { Authorization: 'token' } })
    expect(save).not.toHaveBeenCalled()
    expect(clear).not.toHaveBeenCalled()
  })

  it('keeps the session there was when the server does not accept the handed-over one', async () => {
    refresh.mockRejectedValue(rejection(401))

    await adoptAuthHandoff(true, 'stale')

    expect(save).not.toHaveBeenCalled()
    expect(clear).not.toHaveBeenCalled()
  })

  it('ignores a handover where the instance does not allow one', async () => {
    await adoptAuthHandoff(false, 'token')

    expect(save).not.toHaveBeenCalled()
    expect(refresh).not.toHaveBeenCalled()
  })
})

describe('changePassword', () => {
  beforeEach(() => {
    signIn.mockReset()
    update.mockReset()
  })

  // The change rotates the token key, so this tab's own session dies with
  // every other token and has to be replaced at once.
  it('changes the password and signs this tab back in with it', async () => {
    update.mockResolvedValue({})
    signIn.mockResolvedValue({})

    await changePassword('old-secret', 'new-secret')

    expect(update).toHaveBeenCalledWith('users', 'user1', {
      oldPassword: 'old-secret',
      password: 'new-secret',
      passwordConfirm: 'new-secret',
    })
    expect(signIn).toHaveBeenCalledWith('users', 'user@example.test', 'new-secret')
  })

  it('says the current password is wrong rather than the server message', async () => {
    update.mockRejectedValue(
      new ClientResponseError({
        status: 400,
        response: { message: 'Failed to update record.', data: { oldPassword: { code: 'invalid' } } },
      }),
    )

    await expect(changePassword('nope', 'new-secret')).rejects.toThrow('The current password is wrong.')
    expect(signIn).not.toHaveBeenCalled()
  })
})
