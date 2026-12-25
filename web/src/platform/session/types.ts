/** The session as `/api/auth/session` answers it: the account id and whether the password must change. */
export interface Session {
  user: {
    id: string;
    mustChangePassword: boolean;
  };
  expires: string;
}

type SessionStatus = 'loading' | 'authenticated' | 'unauthenticated';

export interface SessionContextValue {
  data: Session | null;
  status: SessionStatus;
  /** Asks the server to read the account again (after a password change). */
  update: () => Promise<Session | null>;
}

export interface Credentials {
  email: string;
  password: string;
  turnstileToken?: string | null;
  totpCode?: string;
}

export type SignInResult =
  { ok: true } | { ok: false; error: string; totpRequired?: boolean };
