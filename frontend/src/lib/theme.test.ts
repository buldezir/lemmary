/// <reference types="node" />
import { readFileSync } from 'node:fs'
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

const indexHtml = readFileSync(new URL('../../index.html', import.meta.url), 'utf8')
const indexCss = readFileSync(new URL('../index.css', import.meta.url), 'utf8')

describe('index.html boot script', () => {
  test('reads the key the app writes', () => {
    expect(indexHtml).toContain("localStorage.getItem('lemmary-theme')")
  })

  test('paints the dark paper token as the browser chrome', () => {
    const darkBlock = indexCss.slice(indexCss.indexOf(":root[data-theme='dark']"))
    const paper = /--color-paper:\s*(#[0-9a-f]{6})/i.exec(darkBlock)?.[1]
    expect(paper).toBeDefined()
    expect(indexHtml).toContain(`setAttribute('content', '${paper}')`)
  })
})
