import { toLocalPath } from '@/lib/shared/local-path';

/** One value of the address query: a text, or a list for a repeated name. */
type SearchValue = string | string[];
export type SearchParams = Record<string, SearchValue>;

/** The query of an address as `URLSearchParams` reads it; repeated names become lists. */
export function parseSearchParams(searchStr: string): SearchParams {
  const params = new URLSearchParams(searchStr);
  const parsed: SearchParams = {};
  for (const name of params.keys()) {
    const values = params.getAll(name);
    parsed[name] = values.length === 1 ? values[0] : values;
  }
  return parsed;
}

/** The query of an address, with its `?`, as `URLSearchParams` writes it. */
export function stringifySearchParams(search: Record<string, unknown>): string {
  const params = new URLSearchParams();
  for (const [name, value] of Object.entries(search)) {
    if (Array.isArray(value)) {
      for (const item of value) params.append(name, String(item));
    } else if (value !== undefined && value !== null) {
      params.append(name, String(value));
    }
  }
  const query = params.toString();
  return query ? `?${query}` : '';
}

/** A navigation target as TanStack Router takes it: a path, a query object and a hash. */
export interface LocationTarget {
  to: string;
  search: SearchParams;
  hash: string | undefined;
}

/**
 * Splits a path of this application (`/x?y=1#z`) into a navigation target.
 * A target that is not a local path opens the home page (see `toLocalPath`).
 */
export function toLocation(href: string): LocationTarget {
  const local = toLocalPath(href);
  const hashAt = local.indexOf('#');
  const withoutHash = hashAt === -1 ? local : local.slice(0, hashAt);
  const hash = hashAt === -1 ? undefined : local.slice(hashAt + 1) || undefined;
  const queryAt = withoutHash.indexOf('?');
  const pathname = queryAt === -1 ? withoutHash : withoutHash.slice(0, queryAt);
  const query = queryAt === -1 ? '' : withoutHash.slice(queryAt);

  return {
    to: pathname || '/',
    search: parseSearchParams(query),
    hash,
  };
}
