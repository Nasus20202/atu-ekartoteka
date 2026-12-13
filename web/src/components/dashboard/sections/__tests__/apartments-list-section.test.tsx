import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { ApartmentsListSection } from '@/components/dashboard/sections/apartments-list-section';
import {
  APPROVED_ACCOUNT,
  DASHBOARD_USER,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

async function renderSection() {
  return await renderRouted(
    <SectionBoundary>
      <ApartmentsListSection />
    </SectionBoundary>
  );
}

describe('ApartmentsListSection', () => {
  it('lists the apartments with monthly charges for an approved account', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
      '/api/dashboard/monthly-charges': {
        body: [
          {
            apartmentId: 'apt-1',
            charges: [{ period: '202506', totalAmount: '100' }],
          },
        ],
      },
    });

    await renderSection();

    expect(await screen.findByText(/Mieszkanie/)).toBeInTheDocument();
    expect(screen.getByText('Testowa 1/10')).toBeInTheDocument();
  });

  it('hides itself for a pending account', async () => {
    mockApiFetch({
      '/api/account/me': { body: { ...APPROVED_ACCOUNT, status: 'PENDING' } },
      '/api/dashboard/user': { body: DASHBOARD_USER },
      '/api/dashboard/monthly-charges': { body: [] },
    });

    const { container } = await renderSection();

    expect(container.querySelector('h3')).toBeNull();
  });

  it.each([
    ['/api/account/me'],
    ['/api/dashboard/user'],
    ['/api/dashboard/monthly-charges'],
  ])('shows the boundary when %s fails', async (path) => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
      '/api/dashboard/monthly-charges': { body: [] },
      [path]: { status: 500, body: { message: 'boom' } },
    });

    await renderSection();

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('renders the empty list when the user read answers 404', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/monthly-charges': { body: [] },
    });

    await renderSection();

    expect(
      await screen.findByText('Brak przypisanego mieszkania')
    ).toBeInTheDocument();
    expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument();
  });
});
