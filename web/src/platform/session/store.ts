import type { Session } from '@/platform/session/types';

/** `undefined` until the first read of this page load has answered. */
type Snapshot = Session | null | undefined;

let snapshot: Snapshot;
const listeners = new Set<() => void>();

/** The session of this tab, shared by the provider and the actions. */
export const sessionStore = {
  get: (): Snapshot => snapshot,
  set(next: Session | null) {
    snapshot = next;
    listeners.forEach((listener) => listener());
  },
  subscribe(listener: () => void) {
    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  },
  /** Forgets the session, as a new page load does. */
  reset() {
    snapshot = undefined;
  },
};
