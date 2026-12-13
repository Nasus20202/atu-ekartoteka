import { ApiError } from '@/platform/api/api-error';

/** How long a read stays fresh before a mount or focus revalidates it. */
const QUERY_STALE_TIME_MS = 30_000;

/**
 * Shared options of every client query (also the QueryClient defaults):
 * data is fresh for QUERY_STALE_TIME_MS, then revalidated on mount, focus
 * and reconnect in the background; a network or 5xx failure is retried
 * once, a 4xx refusal never.
 */
export const QUERY_OPTIONS = {
  staleTime: QUERY_STALE_TIME_MS,
  refetchOnWindowFocus: true,
  refetchOnReconnect: true,
  retry: (failureCount: number, error: Error) => {
    if (failureCount >= 1) return false;
    return !(error instanceof ApiError && error.status < 500);
  },
  retryDelay: (attemptIndex: number) =>
    Math.min(100 * 2 ** attemptIndex, 1_000),
} as const;
