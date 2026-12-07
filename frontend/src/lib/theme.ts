import { useSyncExternalStore } from 'react'
import type { MessageKey } from '../i18n'

/** The choice, kept in this browser only. index.html reads the same key before the app loads. */
export const THEMES = ['system', 'light', 'dark'] as const
export type Theme = (typeof THEMES)[number]

export const THEME_LABELS: Record<Theme, MessageKey> = {
  system: 'theme.system',
  light: 'theme.light',
  dark: 'theme.dark',
}

const storageKey = 'lemmary-theme'
const darkQuery = '(prefers-color-scheme: dark)'

/** Nothing stored, and anything this build does not know, follows the system. */
export function themeOf(stored: string | null): Theme {
  return stored === 'light' || stored === 'dark' ? stored : 'system'
}

export function resolveTheme(theme: Theme, systemDark: boolean): 'light' | 'dark' {
  if (theme !== 'system') return theme
  return systemDark ? 'dark' : 'light'
}

function storedTheme(): Theme {
  try {
    return themeOf(window.localStorage.getItem(storageKey))
  } catch {
    return 'system'
  }
}

let current = storedTheme()
const listeners = new Set<() => void>()

function apply() {
  const root = document.documentElement
  const resolved = resolveTheme(current, window.matchMedia(darkQuery).matches)
  root.dataset.theme = resolved
  root.style.colorScheme = resolved
  const paper = getComputedStyle(root).getPropertyValue('--color-paper').trim()
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', paper)
}

export function setTheme(next: Theme) {
  try {
    window.localStorage.setItem(storageKey, next)
  } catch {
    // Site data blocked: applied for this page, not remembered.
  }
  current = next
  apply()
  listeners.forEach((listener) => listener())
}

/** Once at startup. The first paint already has the theme; this re-reads the chrome color from CSS and keeps System following the OS. */
export function followSystemTheme() {
  apply()
  window.matchMedia(darkQuery).addEventListener('change', apply)
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useTheme(): Theme {
  return useSyncExternalStore(subscribe, () => current)
}
