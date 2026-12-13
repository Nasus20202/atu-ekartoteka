import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createMockCharge } from '@/__tests__/fixtures';
import { renderRouted } from '@/__tests__/render-routed';
import { ApartmentChargesContent } from '@/components/charges/apartment-charges-content';
import { ApartmentChargesHeader } from '@/components/charges/apartment-charges-header';
import {
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/components/pdf/download-charges-pdf-button', () => ({
  DownloadChargesPdfButton: () => <span>Pobierz PDF</span>,
}));

const APARTMENT = {
  id: 'apt-1',
  number: '10',
  address: 'Testowa',
  building: '1',
  owner: null,
  postalCode: '00-001',
  city: 'Warszawa',
  shareRatio: null,
  homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
  charges: [createMockCharge()],
};

async function renderAt(address: string) {
  return renderRouted(
    <>
      <ApartmentChargesHeader />
      <ApartmentChargesContent />
    </>,
    { path: '/dashboard/charges/:apartmentId', address }
  );
}

describe('ApartmentChargesHeader and ApartmentChargesContent', () => {
  it('shows the apartment label and its charges', async () => {
    mockApiFetch({
      '/api/charges/apartments/apt-1': { body: APARTMENT },
    });

    await renderAt('/dashboard/charges/apt-1');

    expect(
      await screen.findByRole('heading', { name: /Testowa 1\/10/ })
    ).toBeInTheDocument();
    expect(screen.getAllByText('10,50 zł').length).toBeGreaterThan(0);
  });

  it('shows the empty state for an apartment without charges', async () => {
    mockApiFetch({
      '/api/charges/apartments/apt-1': {
        body: { ...APARTMENT, charges: [] },
      },
    });

    await renderAt('/dashboard/charges/apt-1');

    expect(
      await screen.findByText(
        'Nie znaleziono żadnych naliczeń dla tego mieszkania.'
      )
    ).toBeInTheDocument();
  });

  it('redirects to the dashboard when the read is forbidden', async () => {
    mockApiFetch({
      '/api/charges/apartments/apt-1': {
        status: 403,
        body: { message: 'Forbidden' },
      },
    });

    await renderRouted(<ApartmentChargesContent />, {
      path: '/dashboard/charges/:apartmentId',
      address: '/dashboard/charges/apt-1',
      routes: {
        '/dashboard': <p>Panel</p>,
      },
    });

    expect(await screen.findByText('Panel')).toBeInTheDocument();
  });

  it.each([[404], [500]])(
    'shows the boundary when the read fails with %i',
    async (status) => {
      mockApiFetch({
        '/api/charges/apartments/apt-1': {
          status,
          body: { message: 'boom' },
        },
      });

      await renderRouted(
        <SectionBoundary>
          <ApartmentChargesContent />
        </SectionBoundary>,
        { path: '/dashboard/charges/apt-1' }
      );

      expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
    }
  );

  it('shows the skeleton while the charges load', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => undefined))
    );

    const { container } = await renderRouted(<ApartmentChargesContent />, {
      path: '/dashboard/charges/:apartmentId',
      address: '/dashboard/charges/apt-1',
    });

    expect(container.querySelector('h1')).toBeNull();
    expect(screen.queryByText('Brak naliczeń')).not.toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
