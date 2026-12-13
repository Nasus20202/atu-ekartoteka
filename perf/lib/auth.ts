import { check, fail } from 'k6';
import http from 'k6/http';

import { BASE_URL, type Credentials, SESSION_COOKIE } from './config.ts';

const loggedIn: Record<string, boolean> = {};

export function login({ email, password }: Credentials) {
  const res = http.post(
    `${BASE_URL}/api/auth/login`,
    JSON.stringify({ email, password }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'auth login' },
    }
  );

  const cookies = http.cookieJar().cookiesForURL(BASE_URL);
  return check(res, {
    'login 200': (r) => r.status === 200,
    'login sets session cookie': () => Boolean(cookies[SESSION_COOKIE]),
  });
}

// k6 keeps module state per VU and `noCookiesReset` keeps its cookie jar, so each VU signs in once.
export function ensureLoggedIn(credentials: Credentials) {
  if (loggedIn[credentials.email]) return;
  if (!login(credentials)) fail(`login failed for ${credentials.email}`);
  loggedIn[credentials.email] = true;
}
