import { Download, XCircle } from 'lucide-react';

import { ChargeRemovalAlert } from '@/components/import/charge-removal-alert';
import { groupErrors } from '@/components/import/error-groups';
import { GroupedIssues } from '@/components/import/grouped-issues';
import { ImportStatsSections } from '@/components/import/import-stats-sections';
import { ImportWarnings } from '@/components/import/import-warnings';
import { reportableErrors } from '@/components/import/reportable-errors';
import type { ImportResult } from '@/components/import/types';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatUtcDate } from '@/lib/shared/utils';
import { downloadTextFile } from '@/lib/shared/utils/download-file';
import { serialiseErrorsToTxt } from '@/lib/shared/utils/export-errors';

interface ImportResultCardProps {
  result: ImportResult;
  busy?: boolean;
  onConfirmChargeRemovals?: (confirmations: Record<string, number>) => void;
}

export function ImportResultCard({
  result,
  busy = false,
  onConfirmChargeRemovals,
}: ImportResultCardProps) {
  const pendingRemoval = result.pendingChargeRemoval;
  const errors = reportableErrors(result);
  return (
    <Card
      className={
        errors.length > 0 ? 'border-destructive/50 dark:border-red-800' : ''
      }
    >
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-lg">
          {errors.length > 0 && (
            <XCircle className="h-5 w-5 text-destructive" />
          )}
          Wspólnota: {result.hoaId}
        </CardTitle>
        {(result.apartmentsDataDate ||
          result.chargesDataDate ||
          result.notificationsDataDate) && (
          <div className="mt-1 flex flex-wrap gap-3 text-xs text-muted-foreground">
            {result.apartmentsDataDate && (
              <span>
                Mieszkania: {formatUtcDate(new Date(result.apartmentsDataDate))}
              </span>
            )}
            {result.chargesDataDate && (
              <span>
                Naliczenia: {formatUtcDate(new Date(result.chargesDataDate))}
              </span>
            )}
            {result.notificationsDataDate && (
              <span>
                Powiadomienia:{' '}
                {formatUtcDate(new Date(result.notificationsDataDate))}
              </span>
            )}
          </div>
        )}
      </CardHeader>
      <CardContent>
        {pendingRemoval && onConfirmChargeRemovals && (
          <ChargeRemovalAlert
            removal={pendingRemoval}
            busy={busy}
            onConfirm={() =>
              onConfirmChargeRemovals({
                [result.hoaId]: pendingRemoval.removed,
              })
            }
          />
        )}

        {!pendingRemoval && <ImportStatsSections result={result} />}

        {errors.length > 0 && (
          <div className="mt-4 rounded-lg border border-destructive/50 bg-destructive/10 p-3 dark:border-red-800 dark:bg-red-950">
            <div className="mb-2 flex items-center gap-2 text-sm font-medium text-destructive dark:text-red-300">
              <XCircle className="h-4 w-4" />
              Błędy walidacji ({errors.length}) — wspólnota nie została
              zaimportowana
            </div>
            <GroupedIssues
              groups={groupErrors(errors)}
              tone="error"
              formatItem={({ message }) => message}
            />
          </div>
        )}

        <ImportWarnings warnings={result.warnings} />

        {(errors.length > 0 || result.warnings.length > 0) && (
          <div className="mt-4 flex justify-end">
            <Button
              variant="outline"
              size="sm"
              onClick={() => {
                const content = serialiseErrorsToTxt([
                  {
                    hoaId: result.hoaId,
                    errors,
                    warnings: result.warnings.map((w) => ({
                      apartmentExternalId: w.apartmentExternalId,
                      period: w.period,
                      message: w.message,
                    })),
                  },
                ]);
                downloadTextFile(content, `bledy-${result.hoaId}.txt`);
              }}
            >
              <Download className="mr-2 h-4 w-4" />
              Pobierz błędy
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
