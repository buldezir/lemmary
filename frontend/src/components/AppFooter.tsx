import { useAppMeta } from '../hooks/useAppMeta'
import { docsUrl, lang, languageNames, setLanguage, t, type Language } from '../i18n'
import { Combobox } from './Combobox'
import { ThemeSwitcher } from './ThemeSwitcher'

const githubRepoUrl = 'https://github.com/buldezir/lemmary'

function GitHubIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
      className="h-3.5 w-3.5"
      aria-hidden="true"
    >
      <path d="M12 0C5.37 0 0 5.37 0 12c0 5.3 3.44 9.8 8.21 11.39.6.11.82-.26.82-.58 0-.28-.01-1.02-.02-2-3.34.73-4.04-1.61-4.04-1.61-.55-1.39-1.33-1.76-1.33-1.76-1.09-.74.08-.73.08-.73 1.2.09 1.84 1.24 1.84 1.24 1.07 1.84 2.81 1.31 3.5 1 .11-.78.42-1.31.76-1.61-2.67-.3-5.47-1.33-5.47-5.93 0-1.31.47-2.38 1.24-3.22-.12-.3-.54-1.52.12-3.18 0 0 1.01-.32 3.3 1.23a11.5 11.5 0 0 1 3-.4c1.02.01 2.05.14 3 .4 2.29-1.55 3.3-1.23 3.3-1.23.66 1.66.24 2.88.12 3.18.77.84 1.24 1.91 1.24 3.22 0 4.61-2.81 5.62-5.49 5.92.43.37.81 1.1.81 2.22 0 1.61-.01 2.91-.01 3.31 0 .32.22.69.83.57C20.56 21.8 24 17.3 24 12 24 5.37 18.63 0 12 0z" />
    </svg>
  )
}

/**
 * `showLanguage` off on sign-in and inside the app, where Account → Preferences has the choice.
 * `onFeedback` only inside the app: the server relays feedback for signed-in accounts.
 */
export function AppFooter({ showLanguage = true, onFeedback }: { showLanguage?: boolean; onFeedback?: () => void }) {
  const { version, revision } = useAppMeta()
  return (
    <footer className="mt-auto border-t border-line px-4 py-4 text-center text-[11px] uppercase tracking-[0.14em] text-ink-soft">
      <div className="inline-flex flex-wrap items-center justify-center gap-y-1">
        <a
          href="https://lemmary.app"
          target="_blank"
          rel="noopener noreferrer"
          className="transition-colors hover:text-oxblood"
        >
          Lemmary
        </a>
        {version && (
          <a
            href={revision ? `${githubRepoUrl}/commit/${revision}` : undefined}
            target="_blank"
            rel="noopener noreferrer"
            title={revision || undefined}
            className="ml-1.5 whitespace-nowrap normal-case tracking-normal transition-colors hover:text-oxblood"
          >
            {version}
            {revision && ` (${revision.slice(0, 7)})`}
          </a>
        )}
        <span className="mx-2 text-line-strong" aria-hidden="true">
          ·
        </span>
        <a
          href={docsUrl()}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={t('footer.documentation')}
          title={t('footer.documentation')}
          className="inline-flex transition-colors hover:text-oxblood"
        >
          {t('footer.documentation')}
        </a>
        {onFeedback && (
          <>
            <span className="mx-2 text-line-strong" aria-hidden="true">
              ·
            </span>
            <button
              type="button"
              onClick={onFeedback}
              className="uppercase tracking-[0.14em] transition-colors hover:text-oxblood"
            >
              {t('footer.feedback')}
            </button>
          </>
        )}
        <span className="mx-2 text-line-strong" aria-hidden="true">
          ·
        </span>
        <a
          href={githubRepoUrl}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={t('footer.github')}
          title="GitHub"
          className="inline-flex transition-colors hover:text-oxblood"
        >
          <GitHubIcon />
        </a>
        {showLanguage && (
          <>
            <span className="mx-2 text-line-strong" aria-hidden="true">
              ·
            </span>
            <Combobox
              ariaLabel={t('common.language')}
              value={lang}
              options={Object.entries(languageNames).map(([value, label]) => ({ value, label }))}
              onChange={(next) => setLanguage(next as Language)}
              className="w-28 text-left"
              inputClassName="w-full cursor-pointer bg-transparent pr-6 uppercase tracking-[0.14em] outline-none transition-colors hover:text-oxblood focus-visible:outline-2 focus-visible:outline-oxblood"
            />
          </>
        )}
        <span className="mx-2 text-line-strong" aria-hidden="true">
          ·
        </span>
        <ThemeSwitcher />
      </div>
    </footer>
  )
}
