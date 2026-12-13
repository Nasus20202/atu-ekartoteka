import { screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';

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

const NotFoundPage = () => <div>not-found-page</div>;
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

async function renderSection(address: string) {
  return renderRouted(<ApartmentDetailsSection />, {
    path: '/admin/apartments/:hoaId/:apartmentId',
    address,
    boundary: { NotFound: NotFoundPage },
  });
}

describe('ApartmentDetailsSection', () => {
  it('renders the apartment read by the API, without a settlements card', async () => {
    const fetchMock = mockApiFetch({
      [DETAIL_URL]: { body: { ...APARTMENT, settlements: NO_SETTLEMENTS } },
    });

    await renderSection('/admin/apartments/hoa-1/apt-1');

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

    await renderSection('/admin/apartments/hoa-1/apt-1?period=u1&year=r1');

    expect(
      await screen.findByText('settlements-card: Lipowa 5/1, Wspólnota Testowa')
    ).toBeInTheDocument();
  });

  it('does not find a record of another apartment', async () => {
    mockApiFetch({
      [`${DETAIL_URL}?period=other`]: { status: 404 },
    });

    await renderSection('/admin/apartments/hoa-1/apt-1?period=other');

    expect(await screen.findByText('not-found-page')).toBeInTheDocument();
  });

  it('renders the not-found page for an unknown apartment', async () => {
    mockApiFetch({
      [DETAIL_URL]: { status: 404 },
    });

    await renderSection('/admin/apartments/hoa-1/apt-1');

    expect(await screen.findByText('not-found-page')).toBeInTheDocument();
  });
});
