import { Outlet, useLocation } from '@tanstack/react-router';

import { readSession } from '@/platform/guards/read-session';
import { SessionGate } from '@/platform/guards/session-gate';
import {
  lazyPage,
  renderSegmentsAt,
} from '@/platform/router/__tests__/segment-tree';
import type { Segment } from '@/platform/router/segment';
import { useSession } from '@/platform/session/session-provider';
import type { Session } from '@/platform/session/types';

export type Status = 'authenticated' | 'unauthenticated';

export function setSession(status: Status, mustChangePassword = false) {
  const session: Session | null =
    status === 'authenticated'
      ? {
          user: { id: 'u1', mustChangePassword },
          expires: '2027-01-01T00:00:00.000Z',
        }
      : null;
  vi.mocked(readSession).mockResolvedValue(session);
  vi.mocked(useSession).mockReturnValue({
    status,
    data: session,
    update: vi.fn(),
  } as ReturnType<typeof useSession>);
}

export function setAccount(
  account: object | null,
  status = account ? 200 : 401
) {
  global.fetch = vi.fn(async () =>
    account
      ? Response.json({ id: 'u1', ...account })
      : new Response(null, { status })
  ) as typeof fetch;
}

export const ADMIN = { role: 'ADMIN', status: 'APPROVED' };
export const TENANT = { role: 'TENANT', status: 'APPROVED' };
export const PENDING = { role: 'TENANT', status: 'PENDING' };

export function Where() {
  const href = useLocation({ select: (location) => location.href });
  return <p>at {href}</p>;
}

export const Page = () => (
  <>
    <p>strona</p>
    <Where />
  </>
);

/** The pages the guards protect, under the patterns of `@routes`. */
export const APP_TREE: Segment = {
  id: 'pages',
  page: lazyPage(Page),
  children: [
    { path: 'login', page: lazyPage(Page) },
    { path: 'privacy', page: lazyPage(Page) },
    { path: 'change-password', page: lazyPage(Page) },
    {
      path: 'dashboard',
      page: lazyPage(Page),
      children: [{ path: 'votings', page: lazyPage(Page) }],
    },
    {
      path: 'admin',
      page: lazyPage(Page),
      ErrorPage: () => <p>błąd</p>,
      children: [
        { path: 'users', page: lazyPage(Page) },
        { path: 'apartments', page: lazyPage(Page) },
      ],
    },
  ],
};

export const AppRoot = () => (
  <SessionGate>
    <Outlet />
  </SessionGate>
);

export function renderAppAt(path: string) {
  return renderSegmentsAt(path, APP_TREE, { Root: AppRoot });
}
