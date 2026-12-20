import {
  keepPreviousData,
  QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';

import type { Summary } from '../../summary';

const REFRESH_INTERVAL_MS = 2000;
const SUMMARY_URL = '/summary';
const SUMMARY_KEY = ['summary'] as const;

// The summary is polled anyway, so a failed request is not retried: the next
// poll is the retry, and the page says at once that the server is gone
export const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false } },
});

async function request(url: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(url, { cache: 'no-store', ...init });
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return response;
}

async function fetchJson<T>(url: string): Promise<T> {
  return (await (await request(url)).json()) as T;
}

/** Polls what each store holds every two seconds. */
function useSummaryQuery() {
  return useQuery({
    queryKey: SUMMARY_KEY,
    queryFn: () => fetchJson<Summary>(SUMMARY_URL),
    refetchInterval: REFRESH_INTERVAL_MS,
  });
}

export function useSummary() {
  const { data, isError } = useSummaryQuery();
  return { summary: data, online: !isError };
}

/** Keeps the data of a store up to date, loading it only when the store changed. */
export function useLive<T>(store: keyof Summary, url: string) {
  const summary = useSummaryQuery();
  const revision = summary.data?.[store].revision;
  const live = useQuery({
    queryKey: [url, revision],
    queryFn: () => fetchJson<T>(url),
    enabled: revision !== undefined,
    // A revision never changes its data; the next one replaces it
    staleTime: Infinity,
    gcTime: 0,
    placeholderData: keepPreviousData,
  });
  return { data: live.data, online: !summary.isError && !live.isError };
}

/** Sends a change to the mock server, then reloads the stores it changed. */
export function useMockMutation<V>(
  send: (variables: V) => RequestInit & {
    url: string;
  }
) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (variables: V) => {
      const { url, ...init } = send(variables);
      await request(url, init);
    },
    onSettled: () => client.invalidateQueries({ queryKey: SUMMARY_KEY }),
  });
}
