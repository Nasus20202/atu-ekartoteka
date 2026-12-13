import { useEffect } from 'react';

import { logger } from '@/lib/platform/logging/logger';
import { PAGE_TITLES } from '@/lib/shared/document-title';
import { useDocumentTitle } from '@/platform/title';

const PAGE_TITLE = PAGE_TITLES.appError;

/**
 * Last-resort boundary for failures in the root layout. The layout's providers
 * are missing here, so the page uses inline styles only and stands where the
 * old document body stood.
 */
export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useDocumentTitle(PAGE_TITLE);

  useEffect(() => {
    logger.error({ error, digest: error.digest }, 'Root layout error');
  }, [error]);

  return (
    <div
      style={{
        margin: 0,
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        fontFamily: 'system-ui, sans-serif',
        padding: '2rem',
        textAlign: 'center',
      }}
    >
      <main>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700 }}>{PAGE_TITLE}</h1>
        <p>Wystąpił nieoczekiwany błąd. Spróbuj ponownie.</p>
        {error.digest && (
          <p style={{ fontSize: '0.75rem' }}>
            Kod błędu: <code>{error.digest}</code>
          </p>
        )}
        <button type="button" onClick={() => reset()}>
          Spróbuj ponownie
        </button>
      </main>
    </div>
  );
}
