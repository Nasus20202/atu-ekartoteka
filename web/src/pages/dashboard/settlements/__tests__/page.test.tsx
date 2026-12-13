import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';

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

    await renderRouted(<SettlementsPage />, {
      path: '/dashboard/settlements',
      address: '/dashboard/settlements',
      routes: {
        '/dashboard/settlements/:apartmentId': <div>apartment-page</div>,
      },
    });

    // While the read is pending only the skeleton is shown, nothing settled
    expect(screen.getByTestId('card-list-skeleton')).toBeInTheDocument();

    expect(await screen.findByText('apartment-page')).toBeInTheDocument();
    expect(fetchMock.mock.calls).toHaveLength(1);
  });

  it('shows the empty view when there is no apartment', async () => {
    mockApiFetch({
      '/api/settlements/default-apartment': { body: { apartmentId: null } },
    });

    await renderRouted(<SettlementsPage />, {
      path: '/dashboard/settlements',
      address: '/dashboard/settlements',
    });

    expect(
      await screen.findByText('Nie masz przypisanych lokali.')
    ).toBeInTheDocument();
  });

  it('leads back from a settlement that is not found', async () => {
    render(<NotFound />);

    expect(
      screen.getByRole('link', { name: 'Powrót do rozliczeń' })
    ).toHaveAttribute('href', '/dashboard/settlements');
  });
});
