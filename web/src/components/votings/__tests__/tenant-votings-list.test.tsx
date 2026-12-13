import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { TenantVotingsList } from '@/components/votings/tenant-votings-list';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

async function row(id: string, status: string, awaitingVote = false) {
  return {
    id,
    title: `Głosowanie ${id}`,
    status,
    endsAt: null,
    hoaName: 'Lipowa',
    questionCount: 2,
    apartmentCount: 1,
    votedApartmentCount: awaitingVote ? 0 : 1,
    open: status === 'ACTIVE',
    awaitingVote,
  };
}

async function show(body: unknown, status = 200) {
  mockApiFetch({ '/api/votings': { body, status } });
  return await renderRouted(<TenantVotingsList />);
}

describe('TenantVotingsList', () => {
  it('shows an empty state without votings', async () => {
    await show([]);

    expect(await screen.findByText('Brak głosowań')).toBeInTheDocument();
  });

  it('groups active votings and closed votings under their own headings', async () => {
    await show([await row('a', 'ACTIVE', true), await row('r', 'CLOSED')]);

    expect(
      await screen.findByRole('heading', { name: 'Aktywne głosowania' })
    ).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: 'Zakończone głosowania' })
    ).toBeInTheDocument();
    expect(screen.getByTestId('voting-card-a')).toHaveTextContent(
      'Czeka na Twój głos'
    );
    expect(screen.getByTestId('voting-card-r')).toHaveTextContent(
      'Zobacz szczegóły'
    );
  });

  it('leaves out a heading without votings', async () => {
    await show([await row('a', 'ACTIVE')]);

    expect(
      await screen.findByRole('heading', { name: 'Aktywne głosowania' })
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: 'Zakończone głosowania' })
    ).not.toBeInTheDocument();
    expect(screen.getByTestId('voting-card-a')).not.toHaveTextContent(
      'Czeka na Twój głos'
    );
  });
});
