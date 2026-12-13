import { requestSession } from '@/platform/session/client';
import { sessionStore } from '@/platform/session/store';
import type { Session } from '@/platform/session/types';

/** The session of this tab, read from the server only while it is not known yet. */
export function readSession(): Promise<Session | null> {
  const known = sessionStore.get();
  return known !== undefined ? Promise.resolve(known) : requestSession();
}
