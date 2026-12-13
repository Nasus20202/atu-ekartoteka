import { isNotFound } from '@tanstack/react-router';
import { screen } from '@testing-library/react';
import { Component, type ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { TenantVotingDetail } from '@/components/votings/tenant-voting-detail';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const mocks = vi.hoisted(() => ({ ballot: vi.fn() }));

vi.mock('@/components/votings/voting-ballot', () => ({
  VotingBallot: (props: unknown) => {
    mocks.ballot(props);
    return <div>ballot</div>;
  },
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

function voting(status = 'ACTIVE', endsAt: string | null = null) {
  return {
    id: 'v1',
    title: 'Remont dachu',
    description: null,
    status,
    endsAt,
    allowAbstain: true,
    hoaId: 'h1',
    hoaName: 'Lipowa',
    questions: [{ id: 'q1', position: 0, text: 'Czy zgadzasz się?' }],
  };
}

const ownBallot = (choice: string, fromMeeting = false) => ({
  id: `b-${choice}`,
  apartment: 'Lipowa 1/2',
  share: 0.0123,
  fromMeeting,
  answers: { q1: choice },
});

async function detail(overrides: Record<string, unknown> = {}) {
  return {
    voting: voting(),
    ownBallots: [],
    waitingApartments: [{ id: 'a2', label: 'Lipowa 1/3', share: 0.05 }],
    ownedApartmentCount: 1,
    open: true,
    ...overrides,
  };
}

async function show(body: unknown, status = 200) {
  mockApiFetch({ '/api/votings/v1': { body, status } });
  return await renderRouted(
    <CatchNotFound>
      <TenantVotingDetail votingId="v1" />
    </CatchNotFound>
  );
}

describe('TenantVotingDetail', () => {
  beforeEach(() => vi.clearAllMocks());

  it('is not found when the voting is not visible to the owner', async () => {
    await show({ error: 'Not found' }, 404);

    expect(await screen.findByText('not-found')).toBeInTheDocument();
  });

  it('shows the ballot to an owner who has not voted, without results', async () => {
    await show(await detail());

    expect(await screen.findByText('ballot')).toBeInTheDocument();
    expect(mocks.ballot).toHaveBeenCalledWith(
      expect.objectContaining({
        votingId: 'v1',
        apartments: [{ id: 'a2', label: 'Lipowa 1/3', share: 0.05 }],
        severalOwned: false,
      })
    );
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
  });

  it('offers the ballot only for the apartments that have not voted', async () => {
    await show(
      await detail({ ownBallots: [ownBallot('FOR')], ownedApartmentCount: 2 })
    );

    expect(await screen.findByText('ballot')).toBeInTheDocument();
    expect(mocks.ballot).toHaveBeenCalledWith(
      expect.objectContaining({ severalOwned: true })
    );
    expect(
      screen.getByText(
        'Lokal Lipowa 1/2 (udział 1,23%): Twój głos został oddany i potwierdzony'
      )
    ).toBeInTheDocument();
  });

  it('shows the own answers and no ballot once every apartment voted', async () => {
    await show(
      await detail({
        ownBallots: [ownBallot('AGAINST')],
        waitingApartments: [],
      })
    );

    expect(await screen.findByText('Przeciw')).toBeInTheDocument();
    expect(screen.queryByText('ballot')).not.toBeInTheDocument();
  });

  it('explains a passed deadline and shows neither ballot nor results', async () => {
    await show(
      await detail({
        voting: voting('ACTIVE', '2026-05-01T10:00:00.000Z'),
        open: false,
        waitingApartments: [],
      })
    );

    expect(
      await screen.findByText(/Termin głosowania minął/)
    ).toBeInTheDocument();
    expect(screen.getByText(/Zakończono:/)).toBeInTheDocument();
    expect(screen.queryByText('ballot')).not.toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
  });

  it('shows a closed voting its state and own answers, never results', async () => {
    await show(
      await detail({
        voting: voting('CLOSED'),
        ownBallots: [ownBallot('FOR')],
        waitingApartments: [],
        open: false,
      })
    );

    expect(await screen.findByText('Zakończone')).toBeInTheDocument();
    expect(
      screen.getByText(/Głosowanie zostało zakończone/)
    ).toBeInTheDocument();
    expect(screen.getByText('Za')).toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    expect(screen.queryByText('ballot')).not.toBeInTheDocument();
    expect(
      screen.queryByText(/Termin głosowania minął/)
    ).not.toBeInTheDocument();
  });

  it('shows the vote an admin entered after a meeting', async () => {
    await show(
      await detail({
        ownBallots: [ownBallot('AGAINST', true)],
        waitingApartments: [],
      })
    );

    expect(
      await screen.findByText(
        'Lokal Lipowa 1/2 (udział 1,23%): głos oddany na zebraniu i wpisany przez zarządcę'
      )
    ).toBeInTheDocument();
    expect(screen.queryByText('ballot')).not.toBeInTheDocument();
  });
});
