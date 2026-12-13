import { ReactNode } from 'react';

import { SessionProvider as NextAuthSessionProvider } from '@/platform/session';

export function SessionProvider({ children }: { children: ReactNode }) {
  return <NextAuthSessionProvider>{children}</NextAuthSessionProvider>;
}
