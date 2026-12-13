import { QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';

import { createQueryClient } from '@/platform/api/query-client';

interface QueryScopeProps {
  children: React.ReactNode;
}

/**
 * Gives its subtree a query cache that dies with it. A list that starts from
 * data the server just loaded must not be overridden by what an earlier visit
 * left in the shared cache. The local client is never registered as the
 * app-wide singleton, so refresh/clear keep acting on the root cache.
 */
export function QueryScope({ children }: QueryScopeProps) {
  const [client] = useState(createQueryClient);
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}
