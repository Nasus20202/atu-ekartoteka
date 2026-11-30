import {
  APP_LICENSE,
  APP_NAME,
  COPYRIGHT_HOLDER,
  copyrightYears,
  SOURCE_URL,
} from '@/lib/licenses/rules/notices';

const FONT_LICENSE_URL = '/fonts/OFL.txt';

/**
 * Copyright, licence and source notices shown on the licences page and in the
 * "O aplikacji" dialog. The full texts are linked rather than repeated here.
 */
export function LicenseNotices() {
  return (
    <div className="space-y-6 text-sm leading-relaxed">
      <section className="space-y-2">
        <h2 className="text-base font-semibold">{APP_NAME}</h2>
        <p>
          © <span data-year>{copyrightYears()}</span> {COPYRIGHT_HOLDER}
        </p>
        <p>
          Program udostępniany jest na licencji {APP_LICENSE}. Możesz go używać,
          kopiować i zmieniać na warunkach tej licencji.
        </p>
        <p>
          <a
            href={SOURCE_URL}
            target="_blank"
            rel="noopener noreferrer"
            className="text-primary underline underline-offset-4 hover:no-underline"
          >
            Kod źródłowy
          </a>
        </p>
      </section>

      <section className="space-y-2">
        <h2 className="text-base font-semibold">Czcionka Geist</h2>
        <p>
          Copyright (c) 2023 Vercel, in collaboration with basement.studio.
          Czcionka jest udostępniona na licencji SIL Open Font License, Version
          1.1.{' '}
          <a
            href={FONT_LICENSE_URL}
            target="_blank"
            rel="noopener noreferrer"
            className="text-primary underline underline-offset-4 hover:no-underline"
          >
            Pełny tekst licencji
          </a>
        </p>
      </section>
    </div>
  );
}
