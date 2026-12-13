import { type QueryClient, useQuery } from '@tanstack/react-query';

import { homePathFor } from '@/lib/auth/rules/home-path';
import type { AccountMe } from '@/lib/auth/types/account-me';
import { ApiError, HTTP_STATUS } from '@/platform/api/api-error';
import { type ApiKey, apiKey } from '@/platform/api/api-keys';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const ACCOUNT_ME_PATH = '/api/account/me';

const ACCOUNT_KEY = apiKey(ACCOUNT_ME_PATH);

/** The account, or null when the session has none (anonymous or deleted). */
async function fetchAccount(path: string): Promise<AccountMe | null> {
  const response = await fetch(path, {
    headers: { Accept: 'application/json' },
  });
  if (response.status === HTTP_STATUS.unauthorized) return null;
  if (!response.ok) throw new ApiError(path, response.status);
  return response.json();
}

/** The one query of the account: the navbar, the sections and the guards share it. */
const accountQueryOptions = {
  queryKey: ACCOUNT_KEY,
  queryFn: ({ queryKey }: { queryKey: ApiKey }) => fetchAccount(queryKey[1]),
  ...QUERY_OPTIONS,
};

/** The account from the cache, or fetched once; what the route guards read. */
export function ensureAccount(queryClient: QueryClient) {
  return queryClient.ensureQueryData(accountQueryOptions);
}

/**
 * The signed-in account for the client-side guards and the navbar. `account`
 * is undefined while loading and null when the server knows no such user.
 * Pass `enabled: false` to skip the request for an anonymous visitor. Every
 * caller shares one request.
 */
export function useAccount(enabled = true) {
  const { data, error, isLoading } = useQuery<
    AccountMe | null,
    Error,
    AccountMe | null,
    ApiKey
  >({
    ...accountQueryOptions,
    enabled,
  });

  return { account: data, error, isLoading } as const;
}

/**
 * Where `/` leads the signed-in user, or null while that is not known yet.
 * A failed read leads to the dashboard, whose own guard decides again.
 */
export function useHomePath(enabled: boolean): string | null {
  const { account, error } = useAccount(enabled);

  if (!enabled || (account === undefined && !error)) return null;
  return homePathFor(account);
}
