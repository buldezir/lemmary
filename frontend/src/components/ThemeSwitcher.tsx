import { useRef, type KeyboardEvent, type ReactElement } from 'react'
import { t } from '../i18n'
import { setTheme, THEME_LABELS, THEMES, useTheme, type Theme } from '../lib/theme'

const icons: Record<Theme, ReactElement> = {
  system: (
    <>
      <rect x="3" y="4" width="18" height="12" rx="1.5" />
      <path d="M8 20h8M12 16v4" />
    </>
  ),
  light: (
    <>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
    </>
  ),
  dark: <path d="M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5Z" />,
}

/** System, Light and Dark as one segmented radio group, arrow keys moving the choice as native radios do. */
export function ThemeSwitcher() {
  const theme = useTheme()
  const buttons = useRef<(HTMLButtonElement | null)[]>([])

  function onKeyDown(event: KeyboardEvent) {
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key]
    if (!step) return
    event.preventDefault()
    const next = (THEMES.indexOf(theme) + step + THEMES.length) % THEMES.length
    setTheme(THEMES[next])
    buttons.current[next]?.focus()
  }

  return (
    <div
      role="radiogroup"
      aria-label={t('theme.label')}
      onKeyDown={onKeyDown}
      className="inline-flex shrink-0 rounded-xs border border-line-strong p-0.5"
    >
      {THEMES.map((option, index) => {
        const checked = theme === option
        return (
          <button
            key={option}
            ref={(element) => {
              buttons.current[index] = element
            }}
            type="button"
            role="radio"
            aria-checked={checked}
            aria-label={t(THEME_LABELS[option])}
            title={`${t('theme.label')}: ${t(THEME_LABELS[option])}`}
            tabIndex={checked ? 0 : -1}
            onClick={() => setTheme(option)}
            className={`rounded-xs p-1 transition-colors focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-oxblood ${
              checked ? 'bg-ink text-paper' : 'text-ink-soft hover:text-oxblood'
            }`}
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.75"
              strokeLinecap="round"
              strokeLinejoin="round"
              className="h-3.5 w-3.5"
              aria-hidden="true"
            >
              {icons[option]}
            </svg>
          </button>
        )
      })}
    </div>
  )
}
