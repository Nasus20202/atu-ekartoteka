import { act, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { VotingsSection } from '@/components/dashboard/sections/votings-section';
import {
  APPROVED_ACCOUNT,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

const ACTIVE_VOTING = {
  id: 'v1',
  title: 'Remont dachu',
  status: 'ACTIVE',
  endsAt: null,
  hoaName: 'Wspólnota 1',
  questionCount: 1,
  apartmentCount: 2,
  votedApartmentCount: 1,
  open: true,
  awaitingVote: true,
};

describe('VotingsSection', () => {
  it('shows active votings awaiting the vote', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/votings': { body: [ACTIVE_VOTING] },
    });

    render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Remont dachu')).toBeInTheDocument();
    expect(screen.getByText('Zagłosuj')).toBeInTheDocument();
  });

  it('hides itself when there are no votings', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/votings': { body: [] },
    });

    const { container } = render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    expect(container.textContent).toBe('');
  });

  it('does not ask for votings for a pending account', async () => {
    const fetchMock = mockApiFetch({
      '/api/account/me': { body: { ...APPROVED_ACCOUNT, status: 'PENDING' } },
      '/api/dashboard/votings': { body: [ACTIVE_VOTING] },
    });

    render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    await act(async () => {});
    expect(
      fetchMock.mock.calls.some(([url]) => url === '/api/dashboard/votings')
    ).toBe(false);
  });

  it('shows the boundary when the account read fails', async () => {
    mockApiFetch({
      '/api/account/me': { status: 500, body: { message: 'boom' } },
    });

    render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('shows the boundary when the votings read fails', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/votings': { status: 500, body: { message: 'boom' } },
    });

    render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('renders nothing when the votings read answers 404', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
    });

    const { container } = render(
      <SectionBoundary>
        <VotingsSection />
      </SectionBoundary>
    );

    await vi.waitFor(() =>
      expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument()
    );
    expect(container.textContent).toBe('');
  });
});
