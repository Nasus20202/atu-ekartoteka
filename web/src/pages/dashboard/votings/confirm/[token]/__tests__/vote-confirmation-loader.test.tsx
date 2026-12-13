import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import { VoteConfirmationLoader } from '@/pages/dashboard/votings/confirm/[token]/vote-confirmation-loader';

vi.mock('@/components/votings/confirm-vote-card', () => ({
  ConfirmVoteCard: (props: { votingTitle: string; token: string }) => (
    <div>
      card {props.votingTitle} {props.token}
    </div>
  ),
}));

const TOKEN = 'a'.repeat(43);
const UNUSABLE = /Ten link jest nieprawidłowy/;

const LINK = {
  voting: {
    id: 'v1',
    title: 'Remont dachu',
    description: null,
    status: 'ACTIVE',
    endsAt: null,
    allowAbstain: true,
    hoaId: 'h1',
    hoaName: 'Lipowa',
    questions: [{ id: 'q1', position: 0, text: 'Czy zgadzasz się?' }],
  },
  ballots: [
    { apartmentId: 'apt-1', apartment: 'Lipowa 1/1', answers: { q1: 'FOR' } },
  ],
};

function show(token: string = TOKEN) {
  return render(
    <MemoryRouter>
      <VoteConfirmationLoader token={token} />
    </MemoryRouter>
  );
}

describe('VoteConfirmationLoader', () => {
  it('asks the owner to confirm the stored answers', async () => {
    mockApiFetch({ [`/api/votings/confirm/${TOKEN}`]: { body: LINK } });

    show();

    expect(await screen.findByText(`card Remont dachu ${TOKEN}`)).toBeVisible();
  });

  it('does not look anything up for a malformed token', async () => {
    const fetchMock = mockApiFetch({});

    show('123456');

    expect(screen.getByText(UNUSABLE)).toBeVisible();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each([
    ['an unknown or used link', 404],
    ['an expired link', 404],
    ['a foreign link', 403],
    ['a voting that is no longer open', 404],
  ])('shows the unusable view for %s', async (_label, status) => {
    mockApiFetch({
      [`/api/votings/confirm/${TOKEN}`]: {
        body: { error: 'Invalid or expired token' },
        status,
      },
    });

    show();

    expect(await screen.findByText(UNUSABLE)).toBeVisible();
  });
});
