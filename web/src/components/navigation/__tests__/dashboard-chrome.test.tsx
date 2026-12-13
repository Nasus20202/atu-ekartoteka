import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { DashboardChrome } from '@/components/navigation/dashboard-chrome';

vi.mock('@/components/navigation/dashboard-navbar', () => ({
  DashboardNavbar: ({
    isAdmin,
    pendingVotings,
  }: {
    isAdmin?: boolean;
    pendingVotings?: number;
  }) => (
    <nav
      data-admin={String(isAdmin)}
      data-pending-votings={String(pendingVotings)}
    />
  ),
}));

vi.mock('@/components/navigation/dashboard-navbar-skeleton', () => ({
  DashboardNavbarSkeleton: () => <div data-testid="navbar-skeleton" />,
}));

vi.mock('@/components/account/email-verification-banner', () => ({
  EmailVerificationBanner: ({ emailVerified }: { emailVerified: boolean }) =>
    emailVerified ? null : <div data-testid="verification-banner" />,
}));

vi.mock('@/components/account/orphaned-session-sign-out', () => ({
  OrphanedSessionSignOut: () => <div data-testid="orphaned-sign-out" />,
}));

const TENANT = {
  id: 'user-1',
  role: 'TENANT',
  status: 'APPROVED',
  emailVerified: true,
};

let account: object | null;
let accountStatus: number;
let awaitingStatus: number;
let requests: string[];

beforeEach(() => {
  account = TENANT;
  accountStatus = 200;
  awaitingStatus = 200;
  requests = [];
  global.fetch = vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input);
    requests.push(url);
    if (url === '/api/account/me') {
      if (accountStatus !== 200)
        return new Response(null, { status: accountStatus });
      return account
        ? Response.json(account)
        : new Response(null, { status: 401 });
    }
    return awaitingStatus === 200
      ? Response.json({ count: 2 })
      : new Response(null, { status: awaitingStatus });
  }) as typeof fetch;
});

const renderChrome = () => render(<DashboardChrome />);
const navbar = () => screen.findByRole('navigation');

describe('DashboardChrome', () => {
  it('shows the skeleton until the account and the count are known', async () => {
    renderChrome();

    expect(screen.getByTestId('navbar-skeleton')).toBeInTheDocument();
    expect(await navbar()).toHaveAttribute('data-pending-votings', '2');
    expect(screen.queryByTestId('navbar-skeleton')).not.toBeInTheDocument();
  });

  it('renders the tenant navbar with the count of votings waiting for the user', async () => {
    renderChrome();

    expect(await navbar()).toHaveAttribute('data-admin', 'false');
    expect(requests).toEqual(['/api/account/me', '/api/votings/awaiting']);
    expect(screen.queryByTestId('orphaned-sign-out')).not.toBeInTheDocument();
  });

  it('shows admin navigation for an approved admin', async () => {
    account = { ...TENANT, role: 'ADMIN' };
    renderChrome();

    expect(await navbar()).toHaveAttribute('data-admin', 'true');
  });

  it('does not ask for votings for an account that is not approved', async () => {
    account = { ...TENANT, status: 'PENDING' };
    renderChrome();

    expect(await navbar()).toHaveAttribute('data-pending-votings', 'undefined');
    expect(requests).toEqual(['/api/account/me']);
  });

  it('leaves the badge out when the count cannot be read', async () => {
    awaitingStatus = 500;
    renderChrome();

    expect(await navbar()).toHaveAttribute('data-pending-votings', 'undefined');
  });

  it('shows the banner to an unverified account', async () => {
    account = { ...TENANT, emailVerified: false };
    renderChrome();

    expect(
      await screen.findByTestId('verification-banner')
    ).toBeInTheDocument();
  });

  it('keeps the navigation without extras when the account cannot be read', async () => {
    accountStatus = 500;
    renderChrome();

    const nav = await navbar();
    expect(nav).toHaveAttribute('data-admin', 'false');
    expect(nav).toHaveAttribute('data-pending-votings', 'undefined');
    expect(screen.queryByTestId('verification-banner')).not.toBeInTheDocument();
  });

  it('signs out instead of rendering the navbar when the user was deleted', async () => {
    account = null;
    renderChrome();

    expect(await screen.findByTestId('orphaned-sign-out')).toBeInTheDocument();
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });
});
