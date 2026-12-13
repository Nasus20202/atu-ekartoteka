import { act, render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider, useLocation } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { PasswordChangeGate } from '@/platform/guards/password-change-gate';
import { withRouteGuard } from '@/platform/guards/route-guard';
import { createUnauthorizedHandler } from '@/platform/guards/unauthorized-handler';
import { useHomePath } from '@/platform/guards/use-account';
import { useSession } from '@/platform/session/session-provider';

vi.mock('@/platform/session/session-provider', () => ({
  useSession: vi.fn(),
}));

const signOut = vi.hoisted(() => vi.fn());
vi.mock('@/platform/session/actions', () => ({ signOut }));

type Status = 'loading' | 'authenticated' | 'unauthenticated';

function setSession(status: Status, mustChangePassword = false) {
  vi.mocked(useSession).mockReturnValue({
    status,
    data:
      status === 'authenticated'
        ? {
            user: { id: 'u1', mustChangePassword },
            expires: '2027-01-01T00:00:00.000Z',
          }
        : null,
    update: vi.fn(),
  });
}

function setAccount(account: object | null, status = account ? 200 : 401) {
  global.fetch = vi.fn(async () =>
    account
      ? Response.json({ id: 'u1', ...account })
      : new Response(null, { status })
  ) as typeof fetch;
}

const ADMIN = { role: 'ADMIN', status: 'APPROVED' };
const TENANT = { role: 'TENANT', status: 'APPROVED' };
const PENDING = { role: 'TENANT', status: 'PENDING' };

function Where() {
  const { pathname, search } = useLocation();
  return <p>at {pathname + search}</p>;
}

const Page = () => <p>strona</p>;

const busyMarker = () => document.querySelector('[data-app-busy]');

const PATTERNS = [
  '/',
  '/login',
  '/dashboard',
  '/dashboard/votings',
  '/admin',
  '/admin/users',
  '/admin/apartments',
  '/change-password',
  '/privacy',
];

async function renderAt(path: string) {
  const router = createMemoryRouter(
    [
      {
        element: (
          <PasswordChangeGate>
            <Where />
          </PasswordChangeGate>
        ),
        path: '/gate/*',
      },
      ...PATTERNS.map((pattern) => {
        const Guarded = withRouteGuard(Page, pattern);
        return {
          path: pattern,
          element: (
            <>
              <Where />
              <Guarded />
            </>
          ),
          errorElement: <p>błąd</p>,
        };
      }),
    ],
    { initialEntries: [path] }
  );
  await act(async () => {
    render(<RouterProvider router={router} />);
  });
  return router;
}

describe('route guards', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.spyOn(console, 'error').mockImplementation(() => {});
    setAccount(TENANT);
  });

  it('leaves public pages alone, without asking for the account', async () => {
    setSession('unauthenticated');
    await renderAt('/login');

    expect(screen.getByText('strona')).toBeInTheDocument();
    expect(withRouteGuard(Page, '/login')).toBe(Page);
    expect(withRouteGuard(Page, '/not-in-the-table')).toBe(Page);
    expect(fetch).not.toHaveBeenCalled();
  });

  it('shows nothing of the page and marks it busy while the session is loading', async () => {
    setSession('loading');
    await renderAt('/dashboard');

    expect(screen.queryByText('strona')).not.toBeInTheDocument();
    expect(screen.getByText('at /dashboard')).toBeInTheDocument();
    // The old guard rendered null, which a waiting caller took for a settled page
    expect(busyMarker()).toHaveAttribute('data-app-busy', 'session');
    expect(busyMarker()).not.toBeVisible();
  });

  it('marks the page busy while the account is loading, then shows it', async () => {
    setSession('authenticated');
    let answer: (response: Response) => void = () => {};
    global.fetch = vi.fn(
      () => new Promise<Response>((resolve) => (answer = resolve))
    ) as typeof fetch;
    await renderAt('/admin/users');

    expect(busyMarker()).toHaveAttribute('data-app-busy', 'guard');
    expect(screen.queryByText('strona')).not.toBeInTheDocument();

    await act(async () => answer(Response.json({ id: 'u1', ...ADMIN })));

    expect(await screen.findByText('strona')).toBeInTheDocument();
    expect(busyMarker()).toBeNull();
  });

  it('shares one account request between the guards of a session', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    const router = await renderAt('/admin/users');
    await screen.findByText('strona');

    await act(() => router.navigate('/dashboard/votings'));
    await act(() => router.navigate('/admin/apartments'));
    await screen.findByText('strona');

    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it('sends an anonymous visitor of a protected page to the login with the callback', async () => {
    setSession('unauthenticated');
    await renderAt('/admin/users?q=1');

    expect(
      screen.getByText('at /login?callbackUrl=%2Fadmin%2Fusers%3Fq%3D1')
    ).toBeInTheDocument();
  });

  it('remembers the address of a tenant page too', async () => {
    setSession('unauthenticated');
    await renderAt('/dashboard/votings');

    expect(
      screen.getByText('at /login?callbackUrl=%2Fdashboard%2Fvotings')
    ).toBeInTheDocument();
  });

  it('sends an anonymous visitor of the root to the bare login page', async () => {
    setSession('unauthenticated');
    await renderAt('/');

    expect(screen.getByText('at /login')).toBeInTheDocument();
  });

  it('lets any signed-in user into a user page without the account', async () => {
    setSession('authenticated');
    await renderAt('/dashboard');

    expect(screen.getByText('strona')).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it.each([
    [ADMIN, '/admin/apartments'],
    [TENANT, '/dashboard'],
    [null, '/dashboard'],
  ])('sends the root to the home of the role (%j)', async (account, home) => {
    setSession('authenticated');
    setAccount(account);
    await renderAt('/');

    expect(await screen.findByText(`at ${home}`)).toBeInTheDocument();
  });

  it('lets an approved admin in and sends others to the dashboard', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    const view = await renderAt('/admin/users');
    expect(await screen.findByText('strona')).toBeInTheDocument();
    expect(view.state.location.pathname).toBe('/admin/users');
  });

  it.each([[TENANT], [{ role: 'ADMIN', status: 'PENDING' }], [null]])(
    'keeps %j out of the admin area',
    async (account) => {
      setSession('authenticated');
      setAccount(account);
      await renderAt('/admin/users');

      expect(await screen.findByText('at /dashboard')).toBeInTheDocument();
    }
  );

  it('follows the fixed redirect of a route for an allowed visitor', async () => {
    setSession('authenticated');
    setAccount(ADMIN);
    await renderAt('/admin');

    expect(await screen.findByText('at /admin/apartments')).toBeInTheDocument();
  });

  it('lets only an approved account into tenant pages', async () => {
    setSession('authenticated');
    await renderAt('/dashboard/votings');
    expect(await screen.findByText('strona')).toBeInTheDocument();
  });

  it('sends a pending account from a tenant page to the dashboard', async () => {
    setSession('authenticated');
    setAccount(PENDING);
    await renderAt('/dashboard/votings');

    expect(await screen.findByText('at /dashboard')).toBeInTheDocument();
  });

  it('passes a failed account request to the error boundary', async () => {
    setSession('authenticated');
    setAccount(null, 500);
    await renderAt('/admin/users');

    expect(await screen.findByText('błąd')).toBeInTheDocument();
  });
});

describe('PasswordChangeGate', () => {
  it('holds a user who must change the password on the allowed pages', async () => {
    setSession('authenticated', true);
    const router = await renderAt('/gate/dashboard');
    expect(router.state.location.pathname).toBe('/change-password');
  });

  it('closes the change page to a user who does not have to', async () => {
    setSession('authenticated', false);
    const router = await renderAt('/change-password');
    expect(router.state.location.pathname).toBe('/change-password');

    const gated = createMemoryRouter(
      [
        {
          path: '/change-password',
          element: <PasswordChangeGate>formularz</PasswordChangeGate>,
        },
        { path: '/dashboard', element: <p>pulpit</p> },
      ],
      { initialEntries: ['/change-password'] }
    );
    render(<RouterProvider router={gated} />);
    expect(await screen.findByText('pulpit')).toBeInTheDocument();
  });

  it('shows the page otherwise', async () => {
    setSession('unauthenticated');
    await renderAt('/gate/anything');
    expect(screen.getByText('at /gate/anything')).toBeInTheDocument();

    setSession('authenticated', true);
    const allowed = createMemoryRouter(
      [
        {
          path: '/privacy',
          element: <PasswordChangeGate>polityka</PasswordChangeGate>,
        },
      ],
      { initialEntries: ['/privacy'] }
    );
    render(<RouterProvider router={allowed} />);
    expect(screen.getByText('polityka')).toBeInTheDocument();
  });
});

describe('useHomePath', () => {
  const Home = ({ enabled }: { enabled: boolean }) => (
    <p>home: {String(useHomePath(enabled))}</p>
  );

  it('is unknown until the account is read, then the home of the role', async () => {
    setAccount(ADMIN);
    render(<Home enabled />);

    expect(screen.getByText('home: null')).toBeInTheDocument();
    expect(
      await screen.findByText('home: /admin/apartments')
    ).toBeInTheDocument();
  });

  it('asks nothing while disabled', () => {
    setAccount(ADMIN);
    render(<Home enabled={false} />);

    expect(screen.getByText('home: null')).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('falls back to the dashboard when the account cannot be read', async () => {
    setAccount(null, 500);
    render(<Home enabled />);

    expect(await screen.findByText('home: /dashboard')).toBeInTheDocument();
  });
});

describe('createUnauthorizedHandler', () => {
  it('signs out and opens the login page', async () => {
    const navigate = vi.fn().mockResolvedValue(undefined);

    await createUnauthorizedHandler(navigate)();

    expect(signOut).toHaveBeenCalledWith();
    expect(navigate).toHaveBeenCalledWith('/login', { replace: true });
  });
});
