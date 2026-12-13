import { render, screen } from '@testing-library/react';
import { Component, type ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { AdminVotingFormSection } from '@/components/votings/admin-voting-form-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import { NotFoundSignal } from '@/platform/router/signals';

const mocks = vi.hoisted(() => ({ form: vi.fn() }));

vi.mock('@/components/votings/voting-form', () => ({
  VotingForm: (props: unknown) => {
    mocks.form(props);
    return <div>form</div>;
  },
}));

class CatchNotFound extends Component<
  { children: ReactNode },
  { found: boolean }
> {
  state = { found: false };
  static getDerivedStateFromError(error: unknown) {
    return { found: error instanceof NotFoundSignal };
  }
  render() {
    return this.state.found ? <div>not-found</div> : this.props.children;
  }
}

const HOAS = {
  '/api/admin/hoa': {
    body: { homeownersAssociations: [{ id: 'h1', name: 'Lipowa' }] },
  },
};

function draft(overrides: Record<string, unknown> = {}) {
  return {
    voting: {
      id: 'v1',
      title: 'Remont',
      description: null,
      status: 'DRAFT',
      endsAt: '2026-12-01T10:00:00.000Z',
      allowAbstain: false,
      hoaId: 'h1',
      hoaName: 'Lipowa',
      questions: [{ id: 'q1', position: 0, text: 'Czy?' }],
    },
    ballots: [{ ballotId: 'b1' }],
    eligibleVoters: [],
    results: [],
    ballotCount: 1,
    turnoutByApartmentsPercent: 0,
    turnoutBySharePercent: 0,
    totalShare: 0,
    withoutShareCount: 0,
    participatingShare: 0,
    apartmentTotal: 0,
    meetingApartments: [],
    ...overrides,
  };
}

function show(body: unknown, votingId?: string, status = 200) {
  const routes: Record<string, { body: unknown; status?: number }> = {
    ...HOAS,
  };
  if (votingId) routes[`/api/admin/votings/${votingId}`] = { body, status };
  mockApiFetch(routes);
  return render(
    <MemoryRouter>
      <CatchNotFound>
        <AdminVotingFormSection votingId={votingId} />
      </CatchNotFound>
    </MemoryRouter>
  );
}

describe('AdminVotingFormSection', () => {
  it('opens an empty form for a new voting', async () => {
    show(null);

    expect(await screen.findByText('form')).toBeInTheDocument();
    expect(mocks.form).toHaveBeenCalledWith({
      hoas: [{ id: 'h1', name: 'Lipowa' }],
      initial: expect.objectContaining({ hoaId: '', title: '', questions: [] }),
    });
  });

  it('fills the form from an existing draft', async () => {
    show(draft(), 'v1');

    expect(await screen.findByText('form')).toBeInTheDocument();
    expect(mocks.form).toHaveBeenCalledWith(
      expect.objectContaining({
        initial: {
          votingId: 'v1',
          hoaId: 'h1',
          title: 'Remont',
          description: '',
          endsAt: '2026-12-01T10:00:00.000Z',
          allowAbstain: false,
          locked: true,
          questions: ['Czy?'],
        },
      })
    );
  });

  it('is not found for a missing voting', async () => {
    show({ error: 'Not found' }, 'v1', 404);

    expect(await screen.findByText('not-found')).toBeInTheDocument();
  });

  it('is not found for a published voting', async () => {
    const body = draft();
    (body.voting as { status: string }).status = 'ACTIVE';
    show(body, 'v1');

    expect(await screen.findByText('not-found')).toBeInTheDocument();
  });

  it('keeps a draft without a deadline free of one', async () => {
    const body = draft({ ballots: [] });
    const voting = body.voting as unknown as Record<string, unknown>;
    voting.endsAt = null;
    voting.description = 'Opis';
    show(body, 'v1');

    expect(await screen.findByText('form')).toBeInTheDocument();
    expect(mocks.form).toHaveBeenCalledWith(
      expect.objectContaining({
        initial: expect.objectContaining({ endsAt: null, description: 'Opis' }),
      })
    );
  });
});
