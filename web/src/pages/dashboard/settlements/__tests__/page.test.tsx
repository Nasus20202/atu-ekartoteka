import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));

import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import NotFound from '@/pages/dashboard/settlements/not-found';
import SettlementsPage from '@/pages/dashboard/settlements/page';

describe('SettlementsPage', () => {
  it('reads the default apartment once and opens it', async () => {
    const fetchMock = mockApiFetch({
      '/api/settlements/default-apartment': { body: { apartmentId: 'a1' } },
    });

    render(
      <MemoryRouter initialEntries={['/dashboard/settlements']}>
        <Routes>
          <Route path="/dashboard/settlements" element={<SettlementsPage />} />
          <Route
            path="/dashboard/settlements/:apartmentId"
            element={<div>apartment-page</div>}
          />
        </Routes>
      </MemoryRouter>
    );

    // While the read is pending only the skeleton is shown, nothing settled
    expect(screen.getByTestId('card-list-skeleton')).toBeInTheDocument();

    expect(await screen.findByText('apartment-page')).toBeInTheDocument();
    expect(fetchMock.mock.calls).toHaveLength(1);
  });

  it('shows the empty view when there is no apartment', async () => {
    mockApiFetch({
      '/api/settlements/default-apartment': { body: { apartmentId: null } },
    });

    render(
      <MemoryRouter initialEntries={['/dashboard/settlements']}>
        <Routes>
          <Route path="/dashboard/settlements" element={<SettlementsPage />} />
        </Routes>
      </MemoryRouter>
    );

    expect(
      await screen.findByText('Nie masz przypisanych lokali.')
    ).toBeInTheDocument();
  });

  it('leads back from a settlement that is not found', () => {
    render(<NotFound />);

    expect(
      screen.getByRole('link', { name: 'Powrót do rozliczeń' })
    ).toHaveAttribute('href', '/dashboard/settlements');
  });
});
