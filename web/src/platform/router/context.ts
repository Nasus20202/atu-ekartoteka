import type { QueryClient } from '@tanstack/react-query';

/** What every route receives: the client that loaders and guards read through. */
export interface RouterContext {
  queryClient: QueryClient;
}
