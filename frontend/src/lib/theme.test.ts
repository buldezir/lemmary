import { describe, expect, test } from 'vitest'
import { resolveTheme, themeOf } from './theme'

describe('themeOf', () => {
  test('reads a stored light or dark choice', () => {
    expect(themeOf('light')).toBe('light')
    expect(themeOf('dark')).toBe('dark')
  })

  test('follows the system for no choice and anything unknown', () => {
    expect(themeOf(null)).toBe('system')
    expect(themeOf('system')).toBe('system')
    expect(themeOf('Dark')).toBe('system')
    expect(themeOf('')).toBe('system')
  })
})

describe('resolveTheme', () => {
  test('system follows the OS', () => {
    expect(resolveTheme('system', true)).toBe('dark')
    expect(resolveTheme('system', false)).toBe('light')
  })

  test('an explicit choice wins over the OS', () => {
    expect(resolveTheme('dark', false)).toBe('dark')
    expect(resolveTheme('light', true)).toBe('light')
  })
})
