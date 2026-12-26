import { screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { AdminVotingsList } from '@/components/votings/admin-votings-list';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const HOAS_PATH = '/api/admin/hoa';
const LIST_PATH = '/api/admin/votings';

async function show(
  routes: Record<string, { body: unknown; status?: number }>,
  entry = '/admin/votings'
) {
  const fetchMock = mockApiFetch({
    [HOAS_PATH]: { body: { homeownersAssociations: [] } },
    ...routes,
  });
  await renderRouted(<AdminVotingsList />, {
    path: '/admin/votings',
    address: entry,
    routes: { '/dashboard': <div>dashboard</div> },
  });
  return fetchMock;
}

const voting = (overrides: Record<string, unknown> = {}) => ({
  id: 'v1',
  title: 'Remont dachu',
  status: 'ACTIVE',
  endsAt: '2026-12-01T10:00:00.000Z',
  createdAt: '2026-06-01T10:00:00.000Z',
  hoaId: 'h1',
  hoaName: 'Wspólnota Lipowa',
  questionCount: 3,
  ballotCount: 7,
  ...overrides,
});

describe('AdminVotingsList', () => {
  afterEach(() => window.localStorage.clear());

  it('redirects to the dashboard when the API refuses', async () => {
    await show({
      [LIST_PATH]: { body: { error: 'Forbidden' }, status: 403 },
    });

    expect(await screen.findByText('dashboard')).toBeInTheDocument();
  });

  it('shows an empty state without votings', async () => {
    await show({
      [LIST_PATH]: { body: { votings: [], countsByStatus: {} } },
    });

    expect(await screen.findByText('Brak głosowań')).toBeInTheDocument();
  });

  it('asks the API for the filters named in the address', async () => {
    const fetchMock = await show(
      {
        [`${LIST_PATH}?hoa=h1&status=ACTIVE`]: {
          body: { votings: [], countsByStatus: {} },
        },
      },
      '/admin/votings?hoa=h1&status=ACTIVE'
    );

    expect(
      await screen.findByText('Brak pasujących głosowań')
    ).toBeInTheDocument();
    expect(
      fetchMock.mock.calls.some(
        ([url]) => url === `${LIST_PATH}?hoa=h1&status=ACTIVE`
      )
    ).toBe(true);
  });

  it('orders the loaded list in the browser, without asking the API', async () => {
    window.localStorage.setItem('atu:list-view:votings', 'table');
    const fetchMock = await show(
      {
        [LIST_PATH]: {
          body: {
            votings: [
              voting({ id: 'v1', title: 'List 10' }),
              voting({ id: 'v2', title: 'List 2' }),
            ],
            countsByStatus: {},
          },
        },
      },
      '/admin/votings?sort=title&order=asc'
    );

    const table = await screen.findByRole('table', { name: 'Głosowania' });
    const titles = within(table)
      .getAllByRole('row')
      .slice(1)
      .map((row) => within(row).getAllByRole('cell')[0]?.textContent);

    expect(titles[0]).toContain('List 2');
    expect(titles[1]).toContain('List 10');
    // The order stays in the address; the read does not carry it
    expect(fetchMock.mock.calls.every(([url]) => !url.includes('sort='))).toBe(
      true
    );
  });

  it('links every voting to its page with status, HOA and counts', async () => {
    await show({
      [LIST_PATH]: {
        body: {
          votings: [voting()],
          countsByStatus: {},
        },
      },
    });

    expect(
      await screen.findByRole('link', { name: /Remont dachu/ })
    ).toHaveAttribute('href', '/admin/votings/v1');
    expect(screen.getByText('Aktywne')).toBeInTheDocument();
    expect(screen.getByText('Wspólnota Lipowa')).toBeInTheDocument();
    expect(
      screen.getByText(/Pytania: 3 · Oddane głosy: 7/)
    ).toBeInTheDocument();
    expect(screen.getByText(/Termin:/)).toBeInTheDocument();
  });

  it('offers the associations in the filter', async () => {
    await show(
      {
        [HOAS_PATH]: {
          body: { homeownersAssociations: [{ id: 'h1', name: 'Lipowa' }] },
        },
        [`${LIST_PATH}?hoa=h1`]: {
          body: { votings: [], countsByStatus: {} },
        },
      },
      '/admin/votings?hoa=h1'
    );

    expect(
      await screen.findByRole('button', { name: 'Filtr wspólnoty' })
    ).toHaveAccessibleDescription('Lipowa');
  });
});
