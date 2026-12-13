import type { Query } from '@tanstack/react-query';

import { getQueryClient } from '@/platform/api/query-client';

const API_KEY_MARK = 'api';

/** `[mark, path]`: a read is identified by its resource path only. */
export type ApiKey = readonly [typeof API_KEY_MARK, string];

export function apiKey(path: string): ApiKey {
  return [API_KEY_MARK, path];
}

function isApiKey(key: unknown): key is ApiKey {
  return Array.isArray(key) && key[0] === API_KEY_MARK;
}

/**
 * The resource collection of a path: `/api/admin/votings/123` belongs to
 * `/api/admin/votings`, `/api/votings/123` to `/api/votings`; non-API paths
 * are their own collection.
 */
function resourcePrefix(path: string): string {
  const segments = path.split('/').filter(Boolean);
  if (segments[0] !== 'api') return path;
  const width = segments[1] === 'admin' ? 3 : 2;
  return '/' + segments.slice(0, width).join('/');
}

function isAffectedPath(queryPath: string, mutationPath: string): boolean {
  if (resourcePrefix(queryPath) !== resourcePrefix(mutationPath)) return false;
  return (
    queryPath === mutationPath ||
    queryPath.startsWith(mutationPath + '/') ||
    mutationPath.startsWith(queryPath + '/')
  );
}

/** Invalidates every read of the mutation's resource collection. */
export async function invalidateApiQueries(path: string): Promise<void> {
  const all = !path.startsWith('/api/');
  await getQueryClient().invalidateQueries({
    predicate: (query: Query) =>
      isApiKey(query.queryKey) &&
      (all || isAffectedPath(query.queryKey[1], path)),
  });
}

/** Reloads every read; content already on screen stays while it refetches. */
export async function refreshApiData(): Promise<void> {
  await getQueryClient().invalidateQueries({
    predicate: (query: Query) => isApiKey(query.queryKey),
  });
}

/** Forgets every read, for a change of the signed-in user. */
export async function clearApiData(): Promise<void> {
  await getQueryClient().removeQueries({
    predicate: (query: Query) => isApiKey(query.queryKey),
  });
}
