import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { notFound } from '@tanstack/react-router';

import { ApiError, HTTP_STATUS } from '@/platform/api/api-error';
import { apiFetch } from '@/platform/api/api-fetch';
import { type ApiKey, apiKey } from '@/platform/api/api-keys';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const fetchKey = <T>([, path]: ApiKey) => apiFetch<T>(path);

interface UseApiDataOptions {
  /**
   * Keeps the previous read on screen while the address names a new one, so a
   * changed filter or sort does not blank the section into its skeleton.
   */
  keepPreviousData?: boolean;
}

/**
 * A non-suspending read for the sections of a page: each section shows its
 * own skeleton while loading and decides what an `ApiError` means (404 hides
 * a dashboard section, 403 goes to the dashboard, 404 on a detail page is the
 * not-found view), which the suspending `useApi` cannot express. Keys are
 * resource paths only, so revisiting shows cached data and revalidates.
 */
export function useApiData<T>(
  path: string | null,
  options?: UseApiDataOptions
) {
  const key = path ? apiKey(path) : null;

  const { data, error, isLoading } = useQuery<T, Error>({
    queryKey: key ?? [],
    queryFn: ({ queryKey }) => fetchKey<T>(queryKey as ApiKey),
    enabled: key !== null,
    placeholderData: options?.keepPreviousData ? keepPreviousData : undefined,
    ...QUERY_OPTIONS,
  });

  return { data, error, isLoading } as const;
}

export function isApiForbidden(error: unknown): boolean {
  return error instanceof ApiError && error.status === HTTP_STATUS.forbidden;
}

export function isApiNotFoundError(error: unknown): boolean {
  return error instanceof ApiError && error.status === HTTP_STATUS.notFound;
}

/** Shows the route's not-found page. */
export function throwNotFound(): never {
  throw notFound();
}
