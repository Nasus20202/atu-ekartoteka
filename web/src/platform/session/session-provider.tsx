import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useMemo,
  useSyncExternalStore,
} from 'react';

import { refreshSession } from '@/platform/session/actions';
import { requestSession, sessionChannel } from '@/platform/session/client';
import { sessionStore } from '@/platform/session/store';
import type { SessionContextValue } from '@/platform/session/types';

/** A signed-in tab that becomes visible reads the session again at most this often. */
const VISIBLE_REREAD_MS = 5 * 60 * 1000;

const SessionContext = createContext<SessionContextValue | undefined>(
  undefined
);

/**
 * Reads the session once per page load, again when another tab signs in,
 * signs out or changes it, and when this tab becomes visible after a while
 * (which is how an expired session is noticed).
 */
export function SessionProvider({ children }: { children: ReactNode }) {
  const session = useSyncExternalStore(
    sessionStore.subscribe,
    sessionStore.get
  );

  useEffect(() => {
    let lastRead = Date.now();
    if (sessionStore.get() === undefined) void requestSession();

    const reread = () => {
      lastRead = Date.now();
      void requestSession();
    };
    const onVisible = () => {
      const due = Date.now() - lastRead >= VISIBLE_REREAD_MS;
      if (document.visibilityState === 'visible' && sessionStore.get() && due) {
        reread();
      }
    };
    sessionChannel().addEventListener('message', reread);
    document.addEventListener('visibilitychange', onVisible);
    return () => {
      sessionChannel().removeEventListener('message', reread);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, []);

  const value = useMemo<SessionContextValue>(
    () => ({
      data: session ?? null,
      status:
        session === undefined
          ? 'loading'
          : session
            ? 'authenticated'
            : 'unauthenticated',
      update: refreshSession,
    }),
    [session]
  );

  return (
    <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
  );
}

export function useSession(): SessionContextValue {
  const value = useContext(SessionContext);
  if (!value) {
    throw new Error('useSession must be wrapped in a <SessionProvider />');
  }
  return value;
}
