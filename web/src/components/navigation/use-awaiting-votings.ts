import { useQuery } from '@tanstack/react-query';

import { type ApiKey, apiKey } from '@/platform/api/api-keys';
import { fetchJson } from '@/platform/api/fetch-json';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const AWAITING_VOTINGS_PATH = '/api/votings/awaiting';

const AWAITING_KEY = apiKey(AWAITING_VOTINGS_PATH);

interface AwaitingVotings {
  count: number;
}

const fetchAwaiting = ([, path]: ApiKey) => fetchJson<AwaitingVotings>(path);

/**
 * The number of open votings waiting for the user's ballot, for the navbar
 * badge. Only an approved account asks; `settled` turns true once the answer,
 * or a failure that leaves the badge out, is known.
 */
export function useAwaitingVotings(enabled: boolean) {
  const { data, error } = useQuery<
    AwaitingVotings,
    Error,
    AwaitingVotings,
    ApiKey
  >({
    queryKey: AWAITING_KEY,
    queryFn: ({ queryKey }) => fetchAwaiting(queryKey),
    enabled,
    ...QUERY_OPTIONS,
  });

  return {
    count: data?.count,
    settled: !enabled || data !== undefined || error !== null,
  } as const;
}
