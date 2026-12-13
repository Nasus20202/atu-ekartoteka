import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));

import { SettlementsEntry } from '@/components/settlements/settlements-entry';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const ENTRY_PATH = '/api/settlements/default-apartment';

async function renderEntry() {
  return await renderRouted(<SettlementsEntry />, {
    path: '/dashboard/settlements',
    address: '/dashboard/settlements',
    routes: {
      '/dashboard/settlements/:apartmentId': <div>apartment-page</div>,
      '/dashboard': <div>dashboard-page</div>,
    },
  });
}

describe('SettlementsEntry', () => {
  it('opens the first apartment with one read', async () => {
    const fetchMock = mockApiFetch({
      [ENTRY_PATH]: { body: { apartmentId: 'a1' } },
    });

    await renderEntry();

    expect(await screen.findByText('apartment-page')).toBeInTheDocument();
    expect(
      fetchMock.mock.calls.filter(([url]) => url === ENTRY_PATH)
    ).toHaveLength(1);
  });

  it('says when the tenant has no apartment', async () => {
    mockApiFetch({ [ENTRY_PATH]: { body: { apartmentId: null } } });

    const { container } = await renderEntry();

    expect(
      await screen.findByText('Nie masz przypisanych lokali.')
    ).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: 'Rozliczenia' })
    ).toBeInTheDocument();
    expect(
      container.querySelector('.motion-safe\\:animate-fade-in')
    ).not.toBeNull();
  });

  it('sends a tenant without access to the dashboard', async () => {
    mockApiFetch({ [ENTRY_PATH]: { status: 403, body: {} } });

    await renderEntry();

    expect(await screen.findByText('dashboard-page')).toBeInTheDocument();
  });
});
