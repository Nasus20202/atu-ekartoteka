import {
  keepPreviousData,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { useCallback, useState } from 'react';

import type { AssociationStatsState } from '@/components/import/types';
import type { AdminStatsDto } from '@/lib/admin/dto/database-stats-dto';
import {
  ASSOCIATIONS_QUERY_PARAM,
  ASSOCIATIONS_QUERY_VALUE,
} from '@/lib/admin/rules/stats-query';
import { fetchJson } from '@/platform/api/fetch-json';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const STATS_URL = '/api/admin/stats';
const STATS_WITH_ASSOCIATIONS_URL = `${STATS_URL}?${ASSOCIATIONS_QUERY_PARAM}=${ASSOCIATIONS_QUERY_VALUE}`;

/**
 * Database totals on the import page. The per-association totals are part of
 * the same request once the section has been opened, and stay requested after
 * it is closed. The previous data stays on screen while the new key loads.
 */
export function useDatabaseStats() {
  const [associationsRequested, setAssociationsRequested] = useState(false);

  const statsUrl = associationsRequested
    ? STATS_WITH_ASSOCIATIONS_URL
    : STATS_URL;
  const { data, error, isLoading, refetch } = useQuery<AdminStatsDto>({
    queryKey: [statsUrl],
    queryFn: () => fetchJson<AdminStatsDto>(statsUrl),
    placeholderData: keepPreviousData,
    ...QUERY_OPTIONS,
  });

  // Revalidates the current key only, so associations are read again after an
  // import only when they were requested
  const fetchStats = useCallback(async () => {
    await refetch();
  }, [refetch]);

  const requestAssociations = useCallback(() => {
    setAssociationsRequested(true);
  }, []);

  // Placeholder data is dropped when the new key fails; the summary already
  // on screen stays until a read succeeds again.
  const queryClient = useQueryClient();
  const shownData =
    data ??
    (associationsRequested
      ? queryClient.getQueryData<AdminStatsDto>([STATS_URL])
      : undefined);

  const associationsData = shownData?.associations ?? null;
  const associationsMissing =
    associationsRequested && associationsData === null;
  const associations: AssociationStatsState = {
    items: associationsData,
    loading: associationsMissing && error === null,
    // Rows already shown stay on screen when a later refresh fails
    failed: associationsMissing && error !== null,
    request: requestAssociations,
  };

  return {
    dbStats: shownData ?? null,
    // The query also reports loading for a new key whose previous data is still shown
    statsLoading: isLoading && shownData === undefined,
    associations,
    fetchStats,
  };
}
