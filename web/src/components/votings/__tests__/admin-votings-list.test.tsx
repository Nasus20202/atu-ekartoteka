import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';

import { AdminVotingsList } from '@/components/votings/admin-votings-list';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const HOAS_PATH = '/api/admin/hoa';
const DEFAULT_LIST = '/api/admin/votings?sort=createdAt&order=desc';

function show(
  routes: Record<string, { body: unknown; status?: number }>,
  entry = '/admin/votings'
) {
  const fetchMock = mockApiFetch({
    [HOAS_PATH]: { body: { homeownersAssociations: [] } },
    ...routes,
  });
  render(
    <MemoryRouter initialEntries={[entry]}>
      <Routes>
        <Route path="/admin/votings" element={<AdminVotingsList />} />
        <Route path="/dashboard" element={<div>dashboard</div>} />
      </Routes>
    </MemoryRouter>
  );
  return fetchMock;
}

describe('AdminVotingsList', () => {
  it('redirects to the dashboard when the API refuses', async () => {
    show({ [DEFAULT_LIST]: { body: { error: 'Forbidden' }, status: 403 } });

    expect(await screen.findByText('dashboard')).toBeInTheDocument();
  });

  it('shows an empty state without votings', async () => {
    show({ [DEFAULT_LIST]: { body: { votings: [], countsByStatus: {} } } });

    expect(await screen.findByText('Brak głosowań')).toBeInTheDocument();
  });

  it('asks the API for the filters named in the address', async () => {
    const fetchMock = show(
      {
        '/api/admin/votings?hoa=h1&status=ACTIVE&sort=createdAt&order=desc': {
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
        ([url]) =>
          url ===
          '/api/admin/votings?hoa=h1&status=ACTIVE&sort=createdAt&order=desc'
      )
    ).toBe(true);
  });

  it('links every voting to its page with status, HOA and counts', async () => {
    show({
      [DEFAULT_LIST]: {
        body: {
          votings: [
            {
              id: 'v1',
              title: 'Remont dachu',
              status: 'ACTIVE',
              endsAt: '2026-12-01T10:00:00.000Z',
              createdAt: '2026-06-01T10:00:00.000Z',
              hoaId: 'h1',
              hoaName: 'Wspólnota Lipowa',
              questionCount: 3,
              ballotCount: 7,
            },
          ],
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
    show(
      {
        [HOAS_PATH]: {
          body: { homeownersAssociations: [{ id: 'h1', name: 'Lipowa' }] },
        },
        '/api/admin/votings?hoa=h1&sort=createdAt&order=desc': {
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
