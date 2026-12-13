import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));
vi.mock('@/components/pdf/download-settlement-pdf-button', () => ({
  DownloadSettlementPdfButton: () => <span>Pobierz PDF</span>,
}));
vi.mock('@/components/settlements/tenant-settlements-shell', () => ({
  TenantSettlementsShell: (props: object) => (
    <pre data-testid="shell">{JSON.stringify(props)}</pre>
  ),
}));

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { TenantSettlementsSection } from '@/components/settlements/tenant-settlements-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const apartment = {
  id: 'a1',
  address: 'Lipowa',
  building: '5',
  number: '1',
  owner: 'Kowalska Anna',
  homeownersAssociation: { name: 'Wspólnota Testowa' },
};

function renderSection(address: string) {
  return render(
    <MemoryRouter initialEntries={[address]}>
      <Routes>
        <Route
          path="/dashboard/settlements/:apartmentId"
          element={<TenantSettlementsSection />}
        />
        <Route path="/dashboard" element={<div>dashboard-page</div>} />
      </Routes>
    </MemoryRouter>
  );
}

describe('TenantSettlementsSection', () => {
  it('hands the apartment of the path to the page, with the selection of the address', async () => {
    const fetchMock = mockApiFetch({
      '/api/settlements/apartments/a1?period=u1': {
        body: {
          apartments: [apartment],
          apartment,
          data: settlementsDto(),
        },
      },
    });

    const { container } = renderSection('/dashboard/settlements/a1?period=u1');

    expect(await screen.findByTestId('shell')).toHaveTextContent(
      '"apartments":[{"value":"a1","label":"Lipowa 5/1"}]'
    );
    expect(
      fetchMock.mock.calls.filter(
        ([url]) => url === '/api/settlements/apartments/a1?period=u1'
      )
    ).toHaveLength(1);
    expect(
      container.querySelector('.motion-safe\\:animate-fade-in')
    ).not.toBeNull();
  });

  it('does not send the view to the API', async () => {
    const fetchMock = mockApiFetch({
      '/api/settlements/apartments/a1': {
        body: { apartments: [apartment], apartment, data: settlementsDto() },
      },
    });

    renderSection('/dashboard/settlements/a1?view=meters');

    expect(await screen.findByTestId('shell')).toBeInTheDocument();
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      '/api/settlements/apartments/a1',
    ]);
  });

  it('sends a tenant without access to the dashboard', async () => {
    mockApiFetch({
      '/api/settlements/apartments/a1': { status: 403, body: {} },
    });

    renderSection('/dashboard/settlements/a1');

    expect(await screen.findByText('dashboard-page')).toBeInTheDocument();
  });
});
