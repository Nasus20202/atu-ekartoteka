import { apiFetch } from '@/platform/api/api-fetch';
import { type ApiKey, apiKey } from '@/platform/api/api-keys';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

/** The query of a resource path: the same key and fetcher the sections of a page read with. */
export function apiQueryOptions<T>(path: string) {
  return {
    queryKey: apiKey(path) as ApiKey,
    queryFn: () => apiFetch<T>(path),
    ...QUERY_OPTIONS,
  };
}
