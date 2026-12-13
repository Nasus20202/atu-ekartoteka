import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));
vi.mock('@/components/pdf/download-settlement-pdf-button', () => ({
  DownloadSettlementPdfButton: () => <span>Pobierz PDF</span>,
}));

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { renderRouted } from '@/__tests__/render-routed';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import ApartmentSettlementsPage from '@/pages/dashboard/settlements/[apartmentId]/page';
import SettlementsNotFound from '@/pages/dashboard/settlements/not-found';

const apartment = {
  id: 'a1',
  address: 'Lipowa',
  building: '5',
  number: '1',
  owner: 'Kowalska Anna',
  homeownersAssociation: { name: 'Wspólnota Testowa' },
};

function renderPage(address: string) {
  return renderRouted(<ApartmentSettlementsPage />, {
    path: '/dashboard/settlements/:apartmentId',
    address,
    routes: { '/dashboard': <div>dashboard-page</div> },
    boundary: { NotFound: SettlementsNotFound },
  });
}

describe('ApartmentSettlementsPage', () => {
  it('shows a skeleton while the settlements load, then the settlements', async () => {
    const fetchMock = mockApiFetch({
      '/api/settlements/apartments/a1': {
        body: {
          apartments: [apartment],
          apartment,
          data: settlementsDto(),
        },
      },
    });

    await renderPage('/dashboard/settlements/a1');

    expect(screen.getByTestId('card-list-skeleton')).toBeInTheDocument();
    expect(
      await screen.findByRole('heading', { name: 'Rozliczenia' })
    ).toBeInTheDocument();
    expect(screen.queryByTestId('card-list-skeleton')).not.toBeInTheDocument();
    expect(screen.getByText('Nadpłata za media')).toBeInTheDocument();
    expect(fetchMock.mock.calls).toHaveLength(1);
  });

  it('shows the not-found view for an apartment that is not found', async () => {
    mockApiFetch({
      '/api/settlements/apartments/a1': { status: 404, body: {} },
    });

    await renderPage('/dashboard/settlements/a1');

    expect(
      await screen.findByRole('heading', {
        name: 'Rozliczenie nie znalezione',
      })
    ).toBeInTheDocument();
  });

  it('sends a tenant without access to the dashboard', async () => {
    mockApiFetch({
      '/api/settlements/apartments/a1': { status: 403, body: {} },
    });

    await renderPage('/dashboard/settlements/a1');

    expect(await screen.findByText('dashboard-page')).toBeInTheDocument();
  });
});
