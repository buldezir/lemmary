import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { accentContrastText } from '../lib/accent'

export const listboxClassName =
  'absolute z-20 max-h-56 overflow-auto rounded-xs border border-line bg-surface py-1 shadow-sm'
export const listOptionClassName = 'cursor-pointer truncate px-3 py-1.5 text-sm'

export const inputClassName =
  'w-full rounded-xs border border-line-strong bg-bright px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-faint focus:border-oxblood focus:ring-1 focus:ring-oxblood disabled:cursor-not-allowed disabled:opacity-50'
export const dateInputClassName =
  'rounded-xs border border-line-strong bg-surface px-3 py-2 text-sm outline-none focus:border-oxblood focus:ring-1 focus:ring-oxblood'
export const labelClassName = 'flex flex-col gap-1'
export const labelTextClassName =
  'text-[11px] font-semibold uppercase tracking-[0.12em] text-ink-soft'
export const fieldHintClassName = 'max-w-[80ch] text-xs text-ink-soft'

/**
 * Link into the bundled docs site. Opens in a new tab: these appear mid-form,
 * and a same-tab navigation would throw away whatever is half-typed.
 */
export function DocsLink({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="underline hover:text-oxblood"
    >
      {children}
    </a>
  )
}

/**
 * A tab in a page's sub-navigation. `data-[status=active]` is what a router Link
 * sets on itself.
 */
export const tabClassName =
  '-mb-px border-b-2 border-transparent px-1 pb-2 pt-1 text-xs font-semibold uppercase tracking-[0.14em] text-ink-soft transition-colors hover:text-oxblood focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-oxblood data-[status=active]:border-oxblood data-[status=active]:text-oxblood'

export const sectionClassName = 'border border-line bg-surface p-5'
export const sectionTitleClassName =
  'mb-3 border-b border-line pb-2 font-display text-lg font-semibold text-ink'

const buttonVariantClassName = {
  primary: 'bg-ink text-paper hover:bg-oxblood',
  secondary: 'border border-line-strong bg-surface text-ink hover:border-ink hover:bg-bright',
  danger: 'border border-madder/40 bg-madder/5 text-madder hover:bg-madder/10',
} as const

const buttonSizeClassName = {
  md: 'px-4 py-2 text-sm',
  sm: 'px-3 py-1.5 text-sm',
  xs: 'px-2 py-1 text-xs',
} as const

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: keyof typeof buttonVariantClassName
  size?: keyof typeof buttonSizeClassName
}

/** Defaults to type="button" so forms opt into submit explicitly. */
export function Button({
  variant = 'primary',
  size = 'md',
  type = 'button',
  className = '',
  ...props
}: ButtonProps) {
  return (
    <button
      type={type}
      className={`rounded-xs font-medium tracking-wide transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-oxblood disabled:cursor-not-allowed disabled:opacity-50 ${buttonSizeClassName[size]} ${buttonVariantClassName[variant]} ${className}`}
      {...props}
    />
  )
}

export function TrashIcon() {
  return (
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
      <polyline points="3 6 5 6 21 6" />
      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
    </svg>
  )
}

export function AppLogo({ appName, accent }: { appName: string; accent: string }) {
  return (
    <span
      className="flex h-7 w-7 items-center justify-center font-display text-sm font-semibold dark:ring-1 dark:ring-line-strong"
      style={{ backgroundColor: accent, color: accentContrastText(accent) }}
    >
      {appName.trim().charAt(0).toUpperCase() || 'P'}
    </span>
  )
}
