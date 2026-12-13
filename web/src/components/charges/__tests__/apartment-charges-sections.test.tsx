import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { createMockCharge } from '@/__tests__/fixtures';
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

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route
          path="/dashboard/charges/:apartmentId"
          element={
            <>
              <ApartmentChargesHeader />
              <ApartmentChargesContent />
            </>
          }
        />
      </Routes>
    </MemoryRouter>
  );
}

describe('ApartmentChargesHeader and ApartmentChargesContent', () => {
  it('shows the apartment label and its charges', async () => {
    mockApiFetch({
      '/api/charges/apartments/apt-1': { body: APARTMENT },
    });

    renderAt('/dashboard/charges/apt-1');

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

    renderAt('/dashboard/charges/apt-1');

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

    render(
      <MemoryRouter initialEntries={['/dashboard/charges/apt-1']}>
        <Routes>
          <Route
            path="/dashboard/charges/:apartmentId"
            element={<ApartmentChargesContent />}
          />
          <Route path="/dashboard" element={<p>Panel</p>} />
        </Routes>
      </MemoryRouter>
    );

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

      render(
        <MemoryRouter initialEntries={['/dashboard/charges/apt-1']}>
          <SectionBoundary>
            <ApartmentChargesContent />
          </SectionBoundary>
        </MemoryRouter>
      );

      expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
    }
  );

  it('shows the skeleton while the charges load', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => undefined))
    );

    const { container } = render(
      <MemoryRouter initialEntries={['/dashboard/charges/apt-1']}>
        <Routes>
          <Route
            path="/dashboard/charges/:apartmentId"
            element={<ApartmentChargesContent />}
          />
        </Routes>
      </MemoryRouter>
    );

    expect(container.querySelector('h1')).toBeNull();
    expect(screen.queryByText('Brak naliczeń')).not.toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
