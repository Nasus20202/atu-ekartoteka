import { EntityStatsSection } from '@/components/import/entity-stats-section';
import type { ImportResult } from '@/components/import/types';

interface Props {
  result: ImportResult;
}

export function ImportStatsSections({ result }: Props) {
  return (
    <>
      <EntityStatsSection
        stats={result.apartments}
        title="Mieszkania"
        thirdLabel="Dezaktywowanych"
        thirdValue={result.apartments.deleted}
        thirdValueClassName="text-2xl font-bold text-orange-600 dark:text-orange-400"
      />

      {result.charges && (
        <EntityStatsSection
          stats={result.charges}
          title="Naliczenia"
          thirdLabel="Pominiętych"
          thirdValue={result.charges.skipped}
          thirdValueClassName="text-2xl font-bold text-yellow-600 dark:text-yellow-400"
          removed={result.charges.deleted}
        />
      )}

      {result.notifications && (
        <EntityStatsSection
          stats={result.notifications}
          title="Powiadomienia o opłatach"
          thirdLabel="Usuniętych"
          thirdValue={result.notifications.deleted}
          thirdValueClassName="text-2xl font-bold text-red-600 dark:text-red-400"
        />
      )}

      {result.payments && (
        <EntityStatsSection
          stats={result.payments}
          title="Wpłaty"
          thirdLabel="Pominiętych"
          thirdValue={result.payments.skipped}
          thirdValueClassName="text-2xl font-bold text-yellow-600 dark:text-yellow-400"
        />
      )}
    </>
  );
}
