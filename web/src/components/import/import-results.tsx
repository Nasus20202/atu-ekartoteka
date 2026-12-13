import { AlertCircle, Download, XCircle } from 'lucide-react';

import { groupErrors } from '@/components/import/error-groups';
import { GroupedIssues } from '@/components/import/grouped-issues';
import { ImportResultCard } from '@/components/import/import-result-card';
import {
  pendingFirst,
  pendingRemovals,
} from '@/components/import/pending-removals';
import { reportableErrors } from '@/components/import/reportable-errors';
import type { ImportResponse } from '@/components/import/types';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { SuccessMessage } from '@/components/ui/success-message';
import { cn } from '@/lib/shared/utils';
import { downloadTextFile } from '@/lib/shared/utils/download-file';
import { serialiseErrorsToTxt } from '@/lib/shared/utils/export-errors';

interface ImportResultsProps {
  response: ImportResponse | null;
  busy?: boolean;
  onConfirmChargeRemovals?: (confirmations: Record<string, number>) => void;
}

export function ImportResults({
  response,
  busy = false,
  onConfirmChargeRemovals,
}: ImportResultsProps) {
  if (!response) {
    return null;
  }

  const failedHoas = response.results.filter(
    (result) => reportableErrors(result).length > 0
  );
  const removals = pendingRemovals(response.results);
  const pendingCount = Object.keys(removals).length;
  const hasAnyErrors = response.results.some(
    (result) =>
      reportableErrors(result).length > 0 || result.warnings.length > 0
  );

  return (
    <div
      role="region"
      aria-label="Wynik importu"
      className={cn('space-y-4', REVEAL_CLASS)}
    >
      {failedHoas.length > 0 && (
        <Alert variant="destructive">
          <XCircle className="h-4 w-4" />
          <AlertTitle>Wspólnoty z błędami ({failedHoas.length})</AlertTitle>
          <AlertDescription>
            <ul className="mt-1 space-y-1">
              {failedHoas.map((result) => (
                <li key={result.hoaId}>
                  • <span className="font-medium">{result.hoaId}</span>:{' '}
                  {result.errors[0].message}
                  {result.errors.length > 1 &&
                    ` (+${result.errors.length - 1} więcej)`}
                </li>
              ))}
            </ul>
          </AlertDescription>
        </Alert>
      )}

      {response.success && (
        <SuccessMessage>Import zakończony pomyślnie</SuccessMessage>
      )}

      {response.errors.length > 0 && (
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertTitle>Błędy plików ({response.errors.length})</AlertTitle>
          <AlertDescription>
            <GroupedIssues
              groups={groupErrors(response.errors)}
              tone="error"
              formatItem={(error) =>
                `${error.file || error.hoaId}: ${error.message}`
              }
            />
          </AlertDescription>
        </Alert>
      )}

      {hasAnyErrors && (
        <div className="flex justify-end">
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              const entries = response.results
                .filter(
                  (r) => reportableErrors(r).length > 0 || r.warnings.length > 0
                )
                .map((r) => ({
                  hoaId: r.hoaId,
                  errors: reportableErrors(r),
                  warnings: r.warnings.map((w) => ({
                    apartmentExternalId: w.apartmentExternalId,
                    period: w.period,
                    message: w.message,
                  })),
                }));
              const content = serialiseErrorsToTxt(entries);
              downloadTextFile(content, 'bledy-import.txt');
            }}
          >
            <Download className="mr-2 h-4 w-4" />
            Pobierz wszystkie błędy
          </Button>
        </div>
      )}

      {pendingCount > 1 && onConfirmChargeRemovals && (
        <Button
          variant="destructive"
          disabled={busy}
          className="h-auto w-full whitespace-normal py-2 text-center"
          onClick={() => onConfirmChargeRemovals(removals)}
        >
          Zaimportuj ponownie ze wszystkimi usunięciami ({pendingCount})
        </Button>
      )}

      {pendingFirst(response.results).map((result) => (
        <ImportResultCard
          key={result.hoaId}
          result={result}
          busy={busy}
          onConfirmChargeRemovals={onConfirmChargeRemovals}
        />
      ))}
    </div>
  );
}
