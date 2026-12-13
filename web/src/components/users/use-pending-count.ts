import { useQuery } from '@tanstack/react-query';
import { useCallback } from 'react';

import { AccountStatus } from '@/lib/auth/types/account';
import { fetchJson } from '@/platform/api/fetch-json';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const PENDING_COUNT_URL = `/api/admin/users?${new URLSearchParams({
  status: AccountStatus.PENDING,
  limit: '1',
})}`;

interface PendingCountResponse {
  pagination?: { total?: number };
}

async function fetchPendingCount(url: string): Promise<number> {
  const data = await fetchJson<PendingCountResponse>(url);
  return data.pagination?.total ?? 0;
}

/**
 * Number of pending accounts, counted by the database. `initialCount` is the
 * count the server already loaded, so the mount does not request it again.
 */
export function usePendingCount(initialCount?: number) {
  const { data, refetch } = useQuery<number>({
    queryKey: [PENDING_COUNT_URL],
    queryFn: () => fetchPendingCount(PENDING_COUNT_URL),
    ...QUERY_OPTIONS,
    initialData: initialCount,
    staleTime: initialCount === undefined ? QUERY_OPTIONS.staleTime : Infinity,
  });

  const reload = useCallback(() => {
    void refetch();
  }, [refetch]);

  return { pendingCount: data ?? 0, reload };
}
