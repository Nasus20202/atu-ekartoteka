import { render, screen } from '@testing-library/react';
import {
  createMemoryRouter,
  type RouteObject,
  RouterProvider,
} from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));
vi.mock('@/components/pdf/download-settlement-pdf-button', () => ({
  DownloadSettlementPdfButton: () => <span>Pobierz PDF</span>,
}));

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import ApartmentSettlementsPage from '@/pages/dashboard/settlements/[apartmentId]/page';
import SettlementsNotFound from '@/pages/dashboard/settlements/not-found';
import { createRouteBoundary } from '@/platform/router/route-boundary';

const apartment = {
  id: 'a1',
  address: 'Lipowa',
  building: '5',
  number: '1',
  owner: 'Kowalska Anna',
  homeownersAssociation: { name: 'Wspólnota Testowa' },
};

const Boundary = createRouteBoundary({ NotFound: SettlementsNotFound });

function renderPage(address: string) {
  // A data router, as the segment tree builds: it catches a not-found signal
  // thrown on a re-render after the read answers.
  const routes: RouteObject[] = [
    {
      path: '/dashboard/settlements/:apartmentId',
      element: <ApartmentSettlementsPage />,
      errorElement: <Boundary />,
    },
    { path: '/dashboard', element: <div>dashboard-page</div> },
  ];
  const router = createMemoryRouter(routes, { initialEntries: [address] });
  return render(<RouterProvider router={router} />);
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

    renderPage('/dashboard/settlements/a1');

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

    renderPage('/dashboard/settlements/a1');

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

    renderPage('/dashboard/settlements/a1');

    expect(await screen.findByText('dashboard-page')).toBeInTheDocument();
  });
});
