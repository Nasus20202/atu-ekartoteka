import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));

import { SettlementsEntry } from '@/components/settlements/settlements-entry';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const ENTRY_PATH = '/api/settlements/default-apartment';

function renderEntry() {
  return render(
    <MemoryRouter initialEntries={['/dashboard/settlements']}>
      <Routes>
        <Route path="/dashboard/settlements" element={<SettlementsEntry />} />
        <Route
          path="/dashboard/settlements/:apartmentId"
          element={<div>apartment-page</div>}
        />
        <Route path="/dashboard" element={<div>dashboard-page</div>} />
      </Routes>
    </MemoryRouter>
  );
}

describe('SettlementsEntry', () => {
  it('opens the first apartment with one read', async () => {
    const fetchMock = mockApiFetch({
      [ENTRY_PATH]: { body: { apartmentId: 'a1' } },
    });

    renderEntry();

    expect(await screen.findByText('apartment-page')).toBeInTheDocument();
    expect(
      fetchMock.mock.calls.filter(([url]) => url === ENTRY_PATH)
    ).toHaveLength(1);
  });

  it('says when the tenant has no apartment', async () => {
    mockApiFetch({ [ENTRY_PATH]: { body: { apartmentId: null } } });

    const { container } = renderEntry();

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

    renderEntry();

    expect(await screen.findByText('dashboard-page')).toBeInTheDocument();
  });
});
