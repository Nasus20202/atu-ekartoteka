import { sessionStore } from '@/platform/session/store';
import type { Session } from '@/platform/session/types';

const SESSION_PATH = '/api/auth/session';
export const LOGIN_PATH = '/api/auth/login';
export const LOGOUT_PATH = '/api/auth/logout';
export const GOOGLE_PATH = '/api/auth/google';

const CHANNEL_NAME = 'ekartoteka-session';
const JSON_HEADERS = { 'Content-Type': 'application/json' } as const;

type Channel = Pick<
  BroadcastChannel,
  'postMessage' | 'addEventListener' | 'removeEventListener'
>;

const silentChannel: Channel = {
  postMessage: () => {},
  addEventListener: () => {},
  removeEventListener: () => {},
};

let channel: Channel | null = null;

/** The channel that tells the other tabs of this browser the session changed. */
export function sessionChannel(): Channel {
  channel ??=
    typeof BroadcastChannel === 'undefined'
      ? silentChannel
      : new BroadcastChannel(CHANNEL_NAME);
  return channel;
}

/** Tells the other tabs to read the session again. */
export function announceSessionChange() {
  sessionChannel().postMessage('changed');
}

function isSession(value: unknown): value is Session {
  const user = (value as Session | null)?.user;
  return typeof user?.id === 'string';
}

let pendingRead: Promise<Session | null> | null = null;

/**
 * Reads the session and stores it. A failed request counts as no session:
 * nothing is shown as signed in that the server did not confirm. GET reads
 * asked for while one is in flight share it; POST (after the account changed)
 * always asks the server again.
 */
export function requestSession(
  method: 'GET' | 'POST' = 'GET'
): Promise<Session | null> {
  if (method === 'POST') return send(method);
  pendingRead ??= send(method).finally(() => {
    pendingRead = null;
  });
  return pendingRead;
}

async function send(method: 'GET' | 'POST'): Promise<Session | null> {
  let session: Session | null = null;
  try {
    const response = await fetch(SESSION_PATH, {
      method,
      headers: method === 'POST' ? JSON_HEADERS : undefined,
    });
    const body: unknown = response.ok ? await response.json() : null;
    session = isSession(body) ? body : null;
  } catch (error) {
    console.error('Session request failed', error);
  }
  sessionStore.set(session);
  return session;
}

/** A JSON body without the fields that have no value. */
export function jsonBody(fields: Record<string, unknown>): string {
  return JSON.stringify(
    Object.fromEntries(
      Object.entries(fields).filter(
        ([, value]) => value !== undefined && value !== null && value !== ''
      )
    )
  );
}

export { isSession, JSON_HEADERS };
