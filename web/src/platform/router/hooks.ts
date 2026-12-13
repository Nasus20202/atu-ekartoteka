import {
  useLocation,
  useParams as useRouteParams,
} from '@tanstack/react-router';
import { useMemo } from 'react';

/** The path of the current address, without the query. */
export function usePathname(): string {
  return useLocation({ select: (location) => location.pathname });
}

/** The query of the current address; read-only, change it through the router. */
export function useSearchParams(): URLSearchParams {
  const searchStr = useLocation({ select: (location) => location.searchStr });
  return useMemo(() => new URLSearchParams(searchStr), [searchStr]);
}

/** The dynamic segments of the matched routes, e.g. `{ apartmentId }`. */
export function useParams<
  T extends Record<string, string> = Record<string, string>,
>(): T {
  return useRouteParams({ strict: false }) as T;
}
