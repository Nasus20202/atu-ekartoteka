import {
  useLocation,
  useParams as useRouteParams,
  useSearchParams as useRouteSearchParams,
} from 'react-router';

/** The path of the current address, without the query. */
export function usePathname(): string {
  return useLocation().pathname;
}

/** The query of the current address; read-only, change it through the router. */
export function useSearchParams(): URLSearchParams {
  return useRouteSearchParams()[0];
}

/** The dynamic segments of the matched route, e.g. `{ apartmentId }`. */
export function useParams<
  T extends Record<string, string> = Record<string, string>,
>(): T {
  return useRouteParams() as T;
}
