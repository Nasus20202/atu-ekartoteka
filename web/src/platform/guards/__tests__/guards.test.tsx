import { createMemoryHistory, RouterProvider } from '@tanstack/react-router';
import { act, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  ADMIN,
  APP_TREE,
  AppRoot,
  PENDING,
  renderAppAt,
  setAccount,
  setSession,
  TENANT,
} from '@/platform/guards/__tests__/guard-fixtures';
import { createSegmentRouter } from '@/platform/router/__tests__/segment-tree';
vi.mock('@/platform/session/session-provider', () => ({
  useSession: vi.fn(),
}));
vi.mock('@/platform/guards/read-session', () => ({
  readSession: vi.fn(),
}));

describe('route guards', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    setAccount(TENANT);
  });

  it('leaves public pages alone, without asking for the account', async () => {
    setSession('unauthenticated');
    await renderAppAt('/login');

    expect(screen.getByText('strona')).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('sends an anonymous visitor of a protected page to the login with the callback', async () => {
    setSession('unauthenticated');
    await renderAppAt('/admin/users?q=1');

    expect(
      screen.getByText('at /login?callbackUrl=%2Fadmin%2Fusers%3Fq%3D1')
    ).toBeInTheDocument();
  });

  it('remembers the address of a tenant page too', async () => {
    setSession('unauthenticated');
    await renderAppAt('/dashboard/votings');

    expect(
      screen.getByText('at /login?callbackUrl=%2Fdashboard%2Fvotings')
    ).toBeInTheDocument();
  });

  it('sends an anonymous visitor of the root to the bare login page', async () => {
    setSession('unauthenticated');
    await renderAppAt('/');

    expect(screen.getByText('at /login')).toBeInTheDocument();
  });

  it('lets any signed-in user into a user page without the account', async () => {
    setSession('authenticated');
    await renderAppAt('/dashboard');

    expect(screen.getByText('strona')).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('shows a protected page only once the account is read', async () => {
    setSession('authenticated');
    let answer: (response: Response) => void = () => {};
    global.fetch = vi.fn(
      () => new Promise<Response>((resolve) => (answer = resolve))
    ) as typeof fetch;
    const router = createSegmentRouter({
      tree: APP_TREE,
      Root: AppRoot,
      NotFound: () => null,
      history: createMemoryHistory({ initialEntries: ['/admin/users'] }),
    });

    render(<RouterProvider router={router} />);

    expect(screen.queryByText('strona')).not.toBeInTheDocument();
    await vi.waitFor(() => expect(fetch).toHaveBeenCalled());

    await act(async () => answer(Response.json({ id: 'u1', ...ADMIN })));

    expect(await screen.findByText('strona')).toBeInTheDocument();
  });

  it('shares one account request between the guards of a session', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    const { router } = await renderAppAt('/admin/users');
    await screen.findByText('strona');

    await act(() => router.navigate({ to: '/dashboard/votings' }));
    await act(() => router.navigate({ to: '/admin/apartments' }));
    await screen.findByText('strona');

    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it.each([
    [ADMIN, '/admin/apartments'],
    [TENANT, '/dashboard'],
    [null, '/dashboard'],
  ])('sends the root to the home of the role (%j)', async (account, home) => {
    setSession('authenticated');
    setAccount(account);
    await renderAppAt('/');

    expect(await screen.findByText(`at ${home}`)).toBeInTheDocument();
  });

  it('lets an approved admin into the admin area', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    const { router } = await renderAppAt('/admin/users');

    expect(await screen.findByText('strona')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/admin/users');
  });

  it.each([[TENANT], [{ role: 'ADMIN', status: 'PENDING' }], [null]])(
    'keeps %j out of the admin area',
    async (account) => {
      setSession('authenticated');
      setAccount(account);
      await renderAppAt('/admin/users');

      expect(await screen.findByText('at /dashboard')).toBeInTheDocument();
    }
  );

  it('follows the fixed redirect of a route for an allowed visitor', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    await renderAppAt('/admin');

    expect(await screen.findByText('at /admin/apartments')).toBeInTheDocument();
  });

  it('lets an approved account into tenant pages', async () => {
    setSession('authenticated');
    await renderAppAt('/dashboard/votings');

    expect(await screen.findByText('strona')).toBeInTheDocument();
  });

  it('sends a pending account from a tenant page to the dashboard', async () => {
    setSession('authenticated');
    setAccount(PENDING);
    await renderAppAt('/dashboard/votings');

    expect(await screen.findByText('at /dashboard')).toBeInTheDocument();
  });

  it('passes a failed account request to the error page of the segment', async () => {
    setSession('authenticated');
    setAccount(null, 500);
    await renderAppAt('/admin/users');

    expect(await screen.findByText('błąd')).toBeInTheDocument();
  });
});
