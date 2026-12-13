import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { describe, expect, it } from 'vitest';

import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import { createRouteBoundary } from '@/platform/router/route-boundary';

const NotFoundBoundary = createRouteBoundary({
  NotFound: () => <div>not-found-page</div>,
});
import { HoaApartmentsSection } from '@/components/apartments/hoa-apartments-section';

const HOA = {
  id: 'hoa-1',
  externalId: 'W001',
  name: 'Wspólnota Testowa',
  header: null,
  footer: null,
};

const APARTMENT = {
  id: 'a1',
  externalOwnerId: 'W1',
  externalApartmentId: 'A1',
  owner: 'Jan Kowalski',
  email: null,
  address: 'Lipowa',
  building: '5',
  number: '1',
  postalCode: '00-001',
  city: 'Warszawa',
  shareRatio: 0.1,
  isActive: true,
};

function renderSection(address: string) {
  const router = createMemoryRouter(
    [
      {
        path: '/admin/apartments/:hoaId',
        element: <HoaApartmentsSection hoaId="hoa-1" />,
        ErrorBoundary: NotFoundBoundary,
      },
    ],
    { initialEntries: [address] }
  );
  return render(<RouterProvider router={router} />);
}

const pageUrl = (search: string, activeOnly: string) =>
  `/api/admin/apartments?page=1&limit=20&search=${search}&activeOnly=${activeOnly}&hoaId=hoa-1`;

describe('HoaApartmentsSection', () => {
  it('loads the first page for the URL query', async () => {
    const fetchMock = mockApiFetch({
      [pageUrl('17', 'true')]: {
        body: {
          apartments: [APARTMENT],
          hoa: HOA,
          pagination: { page: 1, limit: 20, total: 1, totalPages: 1 },
        },
      },
    });

    renderSection('/admin/apartments/hoa-1?search=17&activeOnly=true');

    expect(await screen.findByText('Lipowa 5/1')).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0]).toBe(pageUrl('17', 'true'));
  });

  it('renders the not-found page for an unknown association', async () => {
    mockApiFetch({
      [pageUrl('', 'false')]: {
        body: {
          apartments: [],
          hoa: null,
          pagination: { page: 1, limit: 20, total: 0, totalPages: 0 },
        },
      },
    });

    renderSection('/admin/apartments/hoa-1');

    expect(await screen.findByText('not-found-page')).toBeInTheDocument();
  });
});
