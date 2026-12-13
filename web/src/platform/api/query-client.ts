import { QueryClient } from '@tanstack/react-query';

import { QUERY_OPTIONS } from '@/platform/api/query-options';

/**
 * The app-wide client. Query defaults come from QUERY_OPTIONS (the one
 * place they are defined); mutations are never retried automatically.
 */
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { ...QUERY_OPTIONS },
      mutations: {
        retry: false,
      },
    },
  });
}

/** The singleton the root provider renders with. */
const queryClient: QueryClient = createQueryClient();

let client: QueryClient = queryClient;

/** The client non-React code (refresh/clear/invalidate) acts on. */
export function getQueryClient(): QueryClient {
  return client;
}

/** Registers the client the root provider renders with. Scoped subtrees do not call this. */
export function setQueryClient(next: QueryClient): void {
  client = next;
}
