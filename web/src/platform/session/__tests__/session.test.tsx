import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { StrictMode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  reloadSession,
  SessionProvider,
  signIn,
  signInWithGoogle,
  signOut,
  useSession,
} from '@/platform/session';
import { browser } from '@/platform/session/browser';
const VISIBLE_REREAD_MS = 5 * 60 * 1000;
import { sessionStore } from '@/platform/session/store';

const INVALID_CREDENTIALS_MESSAGE = 'Nieprawidłowy email lub hasło';

const SESSION = {
  user: { id: 'u1', mustChangePassword: false },
  expires: '2027-01-01T00:00:00.000Z',
};

interface Call {
  url: string;
  method: string;
  body?: string;
}

let calls: Call[] = [];
let session: unknown = null;
let loginStatus = 200;
let loginBody: unknown = { error: 'x' };
let loginRawBody: string | null = null;
const channels: FakeChannel[] = [];

class FakeChannel {
  listeners = new Set<() => void>();
  posted = 0;

  constructor(readonly name: string) {
    channels.push(this);
  }

  postMessage() {
    this.posted++;
    for (const other of channels) {
      if (other !== this) other.listeners.forEach((listener) => listener());
    }
  }

  addEventListener(_type: string, listener: () => void) {
    this.listeners.add(listener);
  }

  removeEventListener(_type: string, listener: () => void) {
    this.listeners.delete(listener);
  }
}

vi.stubGlobal('BroadcastChannel', FakeChannel);

function mockAuthApi() {
  global.fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    calls.push({ url, method, body: init?.body as string | undefined });
    if (url === '/api/auth/session') return Response.json(session);
    if (url === '/api/auth/logout') {
      session = null;
      return new Response(null, { status: 204 });
    }
    if (loginStatus !== 200) {
      if (loginRawBody !== null) {
        return new Response(loginRawBody, { status: loginStatus });
      }
      return Response.json(loginBody, { status: loginStatus });
    }
    session = SESSION;
    return Response.json(SESSION);
  }) as typeof fetch;
}

const reads = () => calls.filter((call) => call.url === '/api/auth/session');
const ourChannel = () => channels[0];

function Probe() {
  const { status, data, update } = useSession();
  return (
    <div>
      <span data-testid="status">{status}</span>
      <span data-testid="user">{data?.user.id ?? '-'}</span>
      <button onClick={() => void update()}>update</button>
    </div>
  );
}

function renderProvider() {
  return render(
    <SessionProvider>
      <Probe />
    </SessionProvider>
  );
}

beforeEach(() => {
  calls = [];
  session = null;
  loginStatus = 200;
  loginBody = { error: 'x' };
  loginRawBody = null;
  sessionStore.reset();
  mockAuthApi();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('SessionProvider', () => {
  it('reads the session once per page load, also in strict mode', async () => {
    session = SESSION;
    render(
      <StrictMode>
        <SessionProvider>
          <Probe />
        </SessionProvider>
      </StrictMode>
    );
    expect(screen.getByTestId('status')).toHaveTextContent('loading');
    await waitFor(() =>
      expect(screen.getByTestId('status')).toHaveTextContent('authenticated')
    );
    expect(screen.getByTestId('user')).toHaveTextContent('u1');
    expect(reads()).toHaveLength(1);
  });

  it('treats a failed read as no session', async () => {
    global.fetch = vi.fn(async () => {
      throw new Error('offline');
    }) as typeof fetch;
    const error = vi.spyOn(console, 'error').mockImplementation(() => {});
    renderProvider();
    await waitFor(() =>
      expect(screen.getByTestId('status')).toHaveTextContent('unauthenticated')
    );
    expect(error).toHaveBeenCalledOnce();
    error.mockRestore();
  });

  it('reads again when another tab announces a change', async () => {
    renderProvider();
    await waitFor(() => expect(reads()).toHaveLength(1));
    session = SESSION;
    act(() => new FakeChannel('ekartoteka-session').postMessage());
    await waitFor(() =>
      expect(screen.getByTestId('status')).toHaveTextContent('authenticated')
    );
    expect(reads()).toHaveLength(2);
  });

  it('reads again on a visible tab at most once per interval, and only when signed in', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    session = SESSION;
    renderProvider();
    await waitFor(() => expect(reads()).toHaveLength(1));
    const show = () => document.dispatchEvent(new Event('visibilitychange'));

    act(show);
    expect(reads()).toHaveLength(1);
    vi.advanceTimersByTime(VISIBLE_REREAD_MS);
    act(show);
    await waitFor(() => expect(reads()).toHaveLength(2));

    session = null;
    await act(() => reloadSession());
    vi.advanceTimersByTime(VISIBLE_REREAD_MS);
    act(show);
    expect(reads()).toHaveLength(3);
  });

  it('update asks the server to read the account again', async () => {
    session = SESSION;
    renderProvider();
    await waitFor(() => expect(reads()).toHaveLength(1));
    const posted = ourChannel().posted;
    await userEvent.click(screen.getByText('update'));
    await waitFor(() => expect(reads()).toHaveLength(2));
    expect(reads()[1].method).toBe('POST');
    expect(ourChannel().posted).toBe(posted + 1);
  });

  it('must be used inside the provider', () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {});
    expect(() => render(<Probe />)).toThrow(/SessionProvider/);
    error.mockRestore();
  });
});

describe('signIn', () => {
  it('posts JSON without empty fields and sets the session from the answer', async () => {
    renderProvider();
    await waitFor(() => expect(reads()).toHaveLength(1));
    const posted = ourChannel().posted;

    let result;
    await act(async () => {
      result = await signIn({
        email: 'a@b.pl',
        password: 'pw',
        turnstileToken: null,
      });
    });
    expect(result).toEqual({ ok: true });
    const login = calls.find((call) => call.url === '/api/auth/login');
    expect(login?.method).toBe('POST');
    expect(JSON.parse(login?.body ?? '')).toEqual({
      email: 'a@b.pl',
      password: 'pw',
    });
    expect(login?.body).not.toContain('null');
    expect(screen.getByTestId('status')).toHaveTextContent('authenticated');
    expect(reads()).toHaveLength(1);
    expect(ourChannel().posted).toBe(posted + 1);
  });

  it('reports refused credentials and any other failure', async () => {
    loginStatus = 401;
    expect(await signIn({ email: 'a', password: 'b' })).toEqual({
      ok: false,
      error: INVALID_CREDENTIALS_MESSAGE,
    });
    loginStatus = 500;
    expect(await signIn({ email: 'a', password: 'b' })).toEqual({
      ok: false,
      error: 'Wystąpił błąd',
    });
    global.fetch = vi.fn(async () => {
      throw new Error('offline');
    }) as typeof fetch;
    const error = vi.spyOn(console, 'error').mockImplementation(() => {});
    expect((await signIn({ email: 'a', password: 'b' })).ok).toBe(false);
    error.mockRestore();
    expect(sessionStore.get()).toBeUndefined();
  });

  it('asks for the second factor when the server answers totp-required', async () => {
    loginStatus = 401;
    loginBody = { code: 'totp-required' };

    expect(await signIn({ email: 'a', password: 'b' })).toEqual({
      ok: false,
      error: 'Wprowadź kod z aplikacji uwierzytelniającej',
      totpRequired: true,
    });
    expect(sessionStore.get()).toBeUndefined();
  });

  it('refuses credentials when the refusal body carries no readable code', async () => {
    loginStatus = 401;
    // A JSON string: the body parses, but it is not an object with a code.
    loginBody = 'just a string';
    expect(await signIn({ email: 'a', password: 'b' })).toEqual({
      ok: false,
      error: INVALID_CREDENTIALS_MESSAGE,
    });

    // Not JSON at all: the body read fails and falls back to no code.
    loginRawBody = 'not-json';
    expect(await signIn({ email: 'a', password: 'b' })).toEqual({
      ok: false,
      error: INVALID_CREDENTIALS_MESSAGE,
    });
  });
});

describe('signOut and Google', () => {
  it('ends the session and tells the other tabs', async () => {
    session = SESSION;
    renderProvider();
    await waitFor(() =>
      expect(screen.getByTestId('status')).toHaveTextContent('authenticated')
    );
    const posted = ourChannel().posted;
    await act(() => signOut());
    expect(calls.at(-1)).toMatchObject({
      url: '/api/auth/logout',
      method: 'POST',
    });
    expect(screen.getByTestId('status')).toHaveTextContent('unauthenticated');
    expect(ourChannel().posted).toBe(posted + 1);
  });

  it('sends only a same-origin path to the Google start', () => {
    const assign = vi.spyOn(browser, 'assign').mockImplementation(() => {});
    signInWithGoogle('/dashboard/charges?x=1');
    signInWithGoogle('/.//evil.example/phish');
    signInWithGoogle('https://evil.example');
    expect(assign.mock.calls.map(([url]) => url)).toEqual([
      '/api/auth/google?callbackUrl=%2Fdashboard%2Fcharges%3Fx%3D1',
      '/api/auth/google?callbackUrl=%2Fdashboard',
      '/api/auth/google?callbackUrl=%2Fdashboard',
    ]);
    assign.mockRestore();
  });
});
