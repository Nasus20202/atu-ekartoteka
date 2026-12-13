import { AlertTriangle } from 'lucide-react';
import { startTransition, useEffect } from 'react';

import { StatusCard } from '@/components/errors/status-card';
import { Button } from '@/components/ui/button';
import { logger } from '@/lib/platform/logging/logger';
import { PAGE_TITLES } from '@/lib/shared/document-title';
import { useRouter } from '@/platform/router';
import { useDocumentTitle } from '@/platform/title';

const PAGE_TITLE = PAGE_TITLES.appError;

export default function Error({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const router = useRouter();
  useDocumentTitle(PAGE_TITLE);

  useEffect(() => {
    logger.error({ error, digest: error.digest }, 'Application error');
  }, [error]);

  return (
    <>
      <StatusCard
        icon={AlertTriangle}
        iconClassName="text-destructive"
        title={PAGE_TITLE}
        actions={
          <>
            <Button onClick={() => reset()}>Spróbuj ponownie</Button>
            <Button
              variant="outline"
              onClick={() =>
                startTransition(() => {
                  router.push('/dashboard');
                  reset();
                })
              }
            >
              Powrót do strony głównej
            </Button>
          </>
        }
      >
        <p>Wystąpił nieoczekiwany błąd. Spróbuj ponownie.</p>
        {error.digest && (
          <p className="mt-3 text-xs">
            Kod błędu: <code className="font-mono">{error.digest}</code>
          </p>
        )}
      </StatusCard>
    </>
  );
}
