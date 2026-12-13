import { QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';

import { getQueryClient, setQueryClient } from '@/platform/api/query-client';

interface QueryProviderProps {
  children: React.ReactNode;
}

/** The root provider: renders the singleton client and registers it for non-React code. */
export function QueryProvider({ children }: QueryProviderProps) {
  const [client] = useState(() => {
    const current = getQueryClient();
    setQueryClient(current);
    return current;
  });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}
