import { render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/apartments/apartment-details-content', () => ({
  ApartmentDetailsContent: (props: { settlements?: ReactNode }) => (
    <div>details{props.settlements}</div>
  ),
}));
vi.mock('@/components/settlements/admin-settlements-card', () => ({
  AdminSettlementsCard: (props: {
    apartmentLabel: string;
    hoaName: string;
  }) => (
    <div>
      settlements-card: {props.apartmentLabel}, {props.hoaName}
    </div>
  ),
}));

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import { createRouteBoundary } from '@/platform/router/route-boundary';

const NotFoundBoundary = createRouteBoundary({
  NotFound: () => <div>not-found-page</div>,
});
import { ApartmentDetailsSection } from '@/components/apartments/apartment-details-section';

const APARTMENT = {
  id: 'apt-1',
  address: 'Lipowa',
  building: '5',
  number: '1',
  homeownersAssociation: { name: 'Wspólnota Testowa' },
};

const NO_SETTLEMENTS = settlementsDto({
  utilityPeriods: [],
  utility: null,
  readings: [],
  readingMeters: [],
  annualPeriods: [],
  annual: null,
});

const DETAIL_URL = '/api/admin/apartments/hoa-1/apt-1';

function renderSection(address: string) {
  const router = createMemoryRouter(
    [
      {
        path: '/admin/apartments/:hoaId/:apartmentId',
        element: <ApartmentDetailsSection />,
        ErrorBoundary: NotFoundBoundary,
      },
    ],
    { initialEntries: [address] }
  );
  return render(<RouterProvider router={router} />);
}

describe('ApartmentDetailsSection', () => {
  it('renders the apartment read by the API, without a settlements card', async () => {
    const fetchMock = mockApiFetch({
      [DETAIL_URL]: { body: { ...APARTMENT, settlements: NO_SETTLEMENTS } },
    });

    renderSection('/admin/apartments/hoa-1/apt-1');

    expect(await screen.findByText('details')).toBeInTheDocument();
    expect(screen.queryByText(/settlements-card/)).not.toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it.each([
    ['utility', { utilityPeriods: settlementsDto().utilityPeriods }],
    ['annual', { annualPeriods: settlementsDto().annualPeriods }],
  ])('shows the card when there are %s settlements', async (_, periods) => {
    mockApiFetch({
      [`${DETAIL_URL}?period=u1&year=r1`]: {
        body: { ...APARTMENT, settlements: { ...NO_SETTLEMENTS, ...periods } },
      },
    });

    renderSection('/admin/apartments/hoa-1/apt-1?period=u1&year=r1');

    expect(
      await screen.findByText('settlements-card: Lipowa 5/1, Wspólnota Testowa')
    ).toBeInTheDocument();
  });

  it('does not find a record of another apartment', async () => {
    mockApiFetch({
      [`${DETAIL_URL}?period=other`]: { status: 404 },
    });

    renderSection('/admin/apartments/hoa-1/apt-1?period=other');

    expect(await screen.findByText('not-found-page')).toBeInTheDocument();
  });

  it('renders the not-found page for an unknown apartment', async () => {
    mockApiFetch({
      [DETAIL_URL]: { status: 404 },
    });

    renderSection('/admin/apartments/hoa-1/apt-1');

    expect(await screen.findByText('not-found-page')).toBeInTheDocument();
  });
});
