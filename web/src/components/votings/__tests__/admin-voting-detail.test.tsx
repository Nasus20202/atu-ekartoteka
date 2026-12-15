import { isNotFound } from '@tanstack/react-router';
import { screen } from '@testing-library/react';
import { Component, type ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { AdminVotingDetail } from '@/components/votings/admin-voting-detail';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/components/votings/meeting-ballots-card', () => ({
  MeetingBallotsCard: ({ ballots }: { ballots: unknown[] }) => (
    <div>meeting-ballots-{ballots.length}</div>
  ),
}));
vi.mock('@/components/votings/voting-status-actions', () => ({
  VotingStatusActions: ({ status }: { status: string }) => (
    <div>actions-{status}</div>
  ),
}));
vi.mock('@/components/votings/notify-voters-dialog', () => ({
  NotifyVotersDialog: () => <div>notify-dialog</div>,
}));

class CatchNotFound extends Component<
  { children: ReactNode },
  { found: boolean }
> {
  state = { found: false };
  static getDerivedStateFromError(error: unknown) {
    return { found: isNotFound(error) };
  }
  render() {
    return this.state.found ? <div>not-found</div> : this.props.children;
  }
}

function voting(status: string, endsAt: string | null = null) {
  return {
    id: 'v1',
    title: 'Remont dachu',
    description: 'Opis głosowania',
    status,
    endsAt,
    allowAbstain: true,
    hoaId: 'h1',
    hoaName: 'Lipowa',
    questions: [{ id: 'q1', position: 0, text: 'Czy zgadzasz się?' }],
  };
}

function detail(overrides: Record<string, unknown> = {}) {
  return {
    voting: voting('ACTIVE'),
    ballots: [
      {
        ballotId: 'b1',
        owner: 'Anna',
        accountName: 'Anna',
        voterEmail: 'anna@example.com',
        apartmentId: 'a1',
        fromMeeting: false,
        apartment: { address: 'Lipowa', building: '1', number: '2' },
        share: 0.3,
        votedAt: '2026-06-01T10:00:00.000Z',
        answers: { q1: 'FOR' },
      },
    ],
    eligibleVoters: [
      {
        id: 'u1',
        name: 'Anna',
        email: 'anna@example.com',
        apartments: [],
        hasVoted: true,
      },
    ],
    results: [
      {
        questionId: 'q1',
        text: 'Czy zgadzasz się?',
        counts: { FOR: 1, AGAINST: 0, ABSTAIN: 0 },
        total: 1,
        shares: { FOR: 0.3, AGAINST: 0, ABSTAIN: 0 },
        totalShare: 0.6,
        passed: false,
        canStillPass: true,
        verdict: 'REJECTED',
      },
    ],
    ballotCount: 1,
    turnoutByApartmentsPercent: 50,
    turnoutBySharePercent: 50,
    totalShare: 0.6,
    sharesAddUp: false,
    withoutShareCount: 0,
    participatingShare: 0.3,
    apartmentTotal: 2,
    meetingApartments: [],
    ...overrides,
  };
}

async function show(body: unknown, status = 200) {
  mockApiFetch({ '/api/admin/votings/v1': { body, status } });
  return await renderRouted(
    <CatchNotFound>
      <AdminVotingDetail votingId="v1" />
    </CatchNotFound>
  );
}

describe('AdminVotingDetail', () => {
  it('is not found for an unknown voting', async () => {
    await show({ error: 'Not found' }, 404);

    expect(await screen.findByText('not-found')).toBeInTheDocument();
  });

  it('shows a draft with its questions and no results', async () => {
    await show(detail({ voting: voting('DRAFT') }));

    expect(await screen.findByText('Remont dachu')).toBeInTheDocument();
    expect(screen.getByText('Czy zgadzasz się?')).toBeInTheDocument();
    expect(screen.getByText('actions-DRAFT')).toBeInTheDocument();
    expect(screen.queryByRole('tab')).not.toBeInTheDocument();
    expect(screen.getByText('meeting-ballots-1')).toBeInTheDocument();
    expect(screen.queryByText('notify-dialog')).not.toBeInTheDocument();
  });

  it('shows turnout, tabs and the notify button for an open voting', async () => {
    await show(detail());

    // The tab of the voters carries the same words as the count
    const [count] = await screen.findAllByText('Oddane głosy');
    expect(count.nextSibling).toHaveTextContent('1');
    expect(screen.getByText('Uprawnione lokale').nextSibling).toHaveTextContent(
      '2'
    );
    expect(
      screen.getByText('Frekwencja (lokale)').nextSibling
    ).toHaveTextContent('50%');
    expect(
      screen.getByText('Frekwencja (udziały)').nextSibling
    ).toHaveTextContent('50%');
    expect(screen.getByRole('tab', { name: 'Wyniki' })).toBeInTheDocument();
    expect(
      screen.getByRole('tab', { name: 'Oddane głosy' })
    ).toBeInTheDocument();
    expect(screen.getByText('notify-dialog')).toBeInTheDocument();
  });

  it('shows the verdict and the shares warning the API sent', async () => {
    await show(detail({ voting: voting('CLOSED') }));

    expect(await screen.findByText('Nieprzyjęta')).toBeInTheDocument();
    expect(
      screen.getByText(/Suma udziałów wspólnoty wynosi 60%/)
    ).toBeVisible();
  });

  it('flags a passed deadline and stops offering notifications', async () => {
    await show(
      detail({ voting: voting('ACTIVE', '2020-01-01T10:00:00.000Z') })
    );

    expect(await screen.findByText(/Zakończono:/)).toBeInTheDocument();
    expect(screen.queryByText('notify-dialog')).not.toBeInTheDocument();
  });

  it('does not offer notifications once the voting is closed', async () => {
    await show(detail({ voting: voting('CLOSED') }));

    expect(await screen.findByText('Remont dachu')).toBeInTheDocument();
    expect(screen.queryByText('notify-dialog')).not.toBeInTheDocument();
    expect(screen.queryByText(/Zakończono:/)).not.toBeInTheDocument();
  });
});
