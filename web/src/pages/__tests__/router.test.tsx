import { RouterProvider } from '@tanstack/react-router';
import { act, cleanup, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { appApi, mockAppApi } from '@/pages/__tests__/app-api-mock';
import { createAppRouter } from '@/pages/router';
import { apiFetch } from '@/platform/api/api-fetch';
import { sessionStore } from '@/platform/session/store';
import { ROUTES } from '@/platform/title/routes';

vi.mock('@marsidev/react-turnstile', () => ({ Turnstile: () => null }));

const mounted: Array<{ unmount: () => void }> = [];

async function renderAt(path: string) {
  window.history.pushState({}, '', path);
  const router = createAppRouter();
  await act(async () => {
    const view = render(<RouterProvider router={router} />);
    mounted.push({ unmount: view.unmount });
  });
  return router;
}

function signInAdmin() {
  appApi.session = SESSION;
  appApi.account = {
    id: 'u1',
    name: 'Admin',
    role: 'ADMIN',
    status: 'APPROVED',
  };
}

const pathOf = (pattern: string) => pattern.replace(/:[a-zA-Z]+/g, 'x1');

const SESSION = {
  user: { id: 'u1', mustChangePassword: false },
  expires: '2027-01-01T00:00:00.000Z',
};

describe('application router', () => {
  beforeEach(() => {
    appApi.session = null;
    appApi.account = null;
    appApi.signOutPosts.length = 0;
    sessionStore.reset();
    window.history.pushState({}, '', '/');
    vi.stubGlobal('BroadcastChannel', undefined);
    vi.spyOn(console, 'error').mockImplementation(() => {});
    mockAppApi();
  });

  afterEach(async () => {
    while (mounted.length > 0) {
      mounted.pop()?.unmount();
    }
    await act(async () => cleanup());
    vi.restoreAllMocks();
    appApi.session = null;
    appApi.account = null;
    sessionStore.reset();
    window.history.pushState({}, '', '/');
  });

  it('shows the login page with its title inside the auth shell', async () => {
    await renderAt('/login');

    expect(await screen.findByLabelText('Email')).toBeInTheDocument();
    expect(screen.getByTestId('auth-skyline')).toBeInTheDocument();
    expect(document.title).toBe('Logowanie | ATU Ekartoteka');
    await waitFor(() =>
      expect(screen.queryByTestId('google-slot-skeleton')).toBeNull()
    );
  });

  it('shows the global 404 for an unknown address', async () => {
    await renderAt('/no-such-page');

    expect(await screen.findByRole('heading', { level: 1 })).toHaveTextContent(
      '404'
    );
    expect(document.title).toBe('Strona nie znaleziona | ATU Ekartoteka');
  });

  it('sends an anonymous visitor of a protected page to the login page', async () => {
    const router = await renderAt('/admin/users?q=1');

    expect(await screen.findByLabelText('Email')).toBeInTheDocument();
    expect(router.state.location.searchStr).toBe(
      '?callbackUrl=%2Fadmin%2Fusers%3Fq%3D1'
    );
    await waitFor(() =>
      expect(screen.queryByTestId('google-slot-skeleton')).toBeNull()
    );
  });

  it('opens the dashboard for an approved admin', async () => {
    signInAdmin();
    await renderAt('/dashboard');
    expect(await screen.findByText('Witaj, Admin!')).toBeInTheDocument();
  });

  // One test per guarded page: a single loop over every route times out
  // under load and lets one slow navigation poison the next assertions.
  const GUARDED = ROUTES.filter(
    (route) => route.guard && route.guard !== 'root' && !route.redirect
  );
  it.each(GUARDED.map((route) => [pathOf(route.pattern)]))(
    'opens %s for an approved admin',
    async (path) => {
      signInAdmin();
      const router = await renderAt(path);

      await waitFor(() => {
        expect(router.state.location.pathname).toBe(path);
        expect(screen.getAllByRole('heading', { level: 1 })).not.toHaveLength(
          0
        );
      });
      const placeholder = screen.queryByTestId('placeholder-page');
      if (placeholder) expect(placeholder).toHaveTextContent(path);
    }
  );

  it('sends the root and /admin to the home of an admin', async () => {
    appApi.session = SESSION;
    appApi.account = { id: 'u1', role: 'ADMIN', status: 'APPROVED' };
    const router = await renderAt('/');

    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/admin/apartments')
    );

    await act(() => router.navigate({ to: '/admin' }));
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/admin/apartments')
    );
  });

  it('opens the public pages without a session', async () => {
    const router = await renderAt('/privacy');
    expect(await screen.findByText('Prywatność test')).toBeInTheDocument();
    expect(screen.getByRole('contentinfo')).toBeInTheDocument();

    for (const [path, title] of [
      ['/forgot-password', 'Przywracanie hasła'],
      ['/reset-password', 'Nieprawidłowy link'],
    ]) {
      await act(() => router.navigate({ to: path }));
      expect(await screen.findByText(title)).toBeInTheDocument();
      expect(router.state.location.pathname).toBe(path);
    }
  });

  it('holds a user who must change the password on the change page', async () => {
    signInAdmin();
    appApi.session = {
      ...SESSION,
      user: { ...SESSION.user, mustChangePassword: true },
    };
    const router = await renderAt('/dashboard');

    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/change-password')
    );
  });

  it('signs out and opens the login page when a read is refused', async () => {
    appApi.session = SESSION;
    appApi.account = {
      id: 'u1',
      name: 'Tenant',
      role: 'TENANT',
      status: 'APPROVED',
    };
    const router = await renderAt('/dashboard');
    await screen.findByText('Witaj, Tenant!');

    await act(async () => {
      await apiFetch('/api/expired').catch(() => undefined);
    });

    expect(appApi.signOutPosts).toHaveLength(1);
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'));
    await waitFor(() =>
      expect(screen.queryByTestId('google-slot-skeleton')).toBeNull()
    );
  });

  it('creates a browser router for the current address', () => {
    const router = createAppRouter();

    expect(router.state.location.pathname).toBe(window.location.pathname);
  });
});
