import { createHash } from 'crypto';

import { BoundedStore } from '../bounded-store';

const SUB_LENGTH = 32;

export interface GoogleIdentity {
  email: string;
  name: string;
  sub: string;
}

export interface GoogleSignIn extends GoogleIdentity {
  timeMs: number;
  /** Queued through the API or the Google page, or typed into the sign-in form */
  source: 'queue' | 'form';
}

export interface GoogleState {
  queued: GoogleIdentity | null;
  signIns: GoogleSignIn[];
}

export const signInStore = new BoundedStore<GoogleSignIn>();
let queued: GoogleIdentity | null = null;

/** The same email always maps to the same Google account. */
export function identityForEmail(
  rawEmail: string,
  rawName: string
): GoogleIdentity {
  const email = rawEmail.trim().toLowerCase();
  const sub = createHash('sha256')
    .update(email)
    .digest('hex')
    .slice(0, SUB_LENGTH);
  return { email, name: rawName.trim() || email.split('@')[0], sub };
}

export function setNextIdentity(identity: GoogleIdentity | null): void {
  queued = identity;
  signInStore.touch();
}

export function takeNextIdentity(): GoogleIdentity | null {
  const identity = queued;
  queued = null;
  return identity;
}

export function googleState(): GoogleState {
  return { queued, signIns: signInStore.newestFirst() };
}
