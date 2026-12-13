import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { DashboardGreeting } from '@/components/dashboard/sections/dashboard-greeting';
import {
  APPROVED_ACCOUNT,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/components/account/orphaned-session-sign-out', () => ({
  OrphanedSessionSignOut: () => <div data-testid="orphaned-sign-out" />,
}));

describe('DashboardGreeting', () => {
  it('greets the user by name with a fade-in', async () => {
    mockApiFetch({ '/api/account/me': { body: APPROVED_ACCOUNT } });

    render(
      <SectionBoundary>
        <DashboardGreeting />
      </SectionBoundary>
    );

    expect(
      await screen.findByRole('heading', { name: 'Witaj, Jan Kowalski!' })
    ).toHaveClass('motion-safe:animate-fade-in');
  });

  it('greets an unnamed user without a comma', async () => {
    mockApiFetch({
      '/api/account/me': { body: { ...APPROVED_ACCOUNT, name: null } },
    });

    render(
      <SectionBoundary>
        <DashboardGreeting />
      </SectionBoundary>
    );

    expect(
      await screen.findByRole('heading', { name: 'Witaj!' })
    ).toBeInTheDocument();
  });

  it('signs out instead of redirecting when the user was deleted', async () => {
    mockApiFetch({ '/api/account/me': { status: 401, body: {} } });

    render(
      <SectionBoundary>
        <DashboardGreeting />
      </SectionBoundary>
    );

    expect(await screen.findByTestId('orphaned-sign-out')).toBeInTheDocument();
  });

  it('shows the boundary when the account read fails', async () => {
    mockApiFetch({
      '/api/account/me': { status: 500, body: { message: 'boom' } },
    });

    render(
      <SectionBoundary>
        <DashboardGreeting />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('keeps the skeleton while the account is loading', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => undefined))
    );

    const { container } = render(
      <SectionBoundary>
        <DashboardGreeting />
      </SectionBoundary>
    );

    await vi.waitFor(() =>
      expect(container.textContent).not.toContain('Witaj')
    );
    expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
