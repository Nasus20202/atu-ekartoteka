import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';

import { AdminVotingsBrowser } from '@/components/votings/admin-votings-browser';
import type { VotingListItemDto } from '@/lib/voting/dto/voting-dto';
import { type VotingListQuery } from '@/lib/voting/rules/voting-list-query';
import { resetAddressSearch } from '@/platform/router/address-search';

const ALL_VOTINGS = {
  hoaId: null,
  status: null,
  sort: { key: 'createdAt', direction: 'desc' },
} as const;

const PATH = '/admin/votings';

const VOTING: VotingListItemDto = {
  id: 'v1',
  title: 'Remont dachu',
  status: 'ACTIVE',
  endsAt: null,
  createdAt: '2026-06-01T10:00:00.000Z',
  hoaId: 'h1',
  hoaName: 'Lipowa',
  questionCount: 3,
  ballotCount: 7,
};

const renderBrowser = (
  query: VotingListQuery = ALL_VOTINGS,
  votings = [VOTING],
  address = PATH
) => {
  window.history.replaceState(null, '', address);
  return render(
    <AdminVotingsBrowser
      votings={votings}
      query={query}
      hoas={[{ id: 'h1', name: 'Lipowa' }]}
    />
  );
};

const click = (name: string) =>
  userEvent.click(screen.getByRole('button', { name }));

describe('AdminVotingsBrowser', () => {
  beforeEach(() => {
    resetAddressSearch();
    window.localStorage.clear();
    window.history.replaceState(null, '', PATH);
  });

  it('switches from cards to an animated table with sortable columns', async () => {
    renderBrowser();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();

    await click('Tabela');

    const table = screen.getByRole('table', { name: 'Głosowania' });
    expect(table.closest('.motion-safe\\:animate-view-switch')).not.toBeNull();
    const [, row] = within(table).getAllByRole('row');
    expect(row).toHaveTextContent('Remont dachu');
    expect(row).toHaveTextContent('Lipowa');
    expect(row).toHaveTextContent('Aktywne');
    expect(
      screen.getByRole('columnheader', { name: 'Utworzono' })
    ).toHaveAttribute('aria-sort', 'descending');
    // The headings sort here, so the select of the cards is gone
    expect(
      screen.queryByRole('button', { name: 'Sortowanie' })
    ).not.toBeInTheDocument();

    await click('Oddane głosy');

    expect(window.location.search).toBe('?sort=ballots&order=asc');
  });

  it('sorts the cards with the select', async () => {
    renderBrowser();

    await click('Sortowanie');
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'Tytuł, rosnąco' })
    );

    expect(window.location.search).toBe('?sort=title&order=asc');
  });

  it('filters by state and by association', async () => {
    renderBrowser();

    await click('Filtr stanu');
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'Zakończone' })
    );
    expect(window.location.search).toBe('?status=CLOSED');

    await click('Filtr wspólnoty');
    await userEvent.click(screen.getByRole('option', { name: 'Lipowa' }));
    expect(window.location.search).toBe('?status=CLOSED&hoa=h1');
  });

  it('offers to clear filters that match nothing', async () => {
    renderBrowser(
      { ...ALL_VOTINGS, status: 'DRAFT' },
      [],
      `${PATH}?status=DRAFT&hoa=h1`
    );

    await click('Wyczyść filtry');

    expect(window.location.search).toBe('');
    expect(window.location.pathname).toBe(PATH);
  });

  it.each([
    [null, '—'],
    ['2026-12-15T11:00:00.000Z', /15 grudnia 2026/],
  ])('shows the deadline %j in the table', async (endsAt, shown) => {
    renderBrowser(ALL_VOTINGS, [{ ...VOTING, endsAt }]);

    await click('Tabela');

    expect(screen.getByRole('cell', { name: shown })).toBeInTheDocument();
  });

  it('animates the cards in when their order changes', () => {
    const { rerender } = renderBrowser();
    const animated = () =>
      screen.getByRole('list').closest('.motion-safe\\:animate-view-switch');
    const before = animated();
    expect(before).not.toBeNull();

    rerender(
      <AdminVotingsBrowser
        votings={[VOTING]}
        query={{ ...ALL_VOTINGS, sort: { key: 'title', direction: 'asc' } }}
        hoas={[{ id: 'h1', name: 'Lipowa' }]}
      />
    );

    expect(animated()).not.toBe(before);
  });
});
