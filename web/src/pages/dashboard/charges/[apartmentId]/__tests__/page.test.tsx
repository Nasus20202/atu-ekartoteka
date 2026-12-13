import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createMockCharge } from '@/__tests__/fixtures';
import { renderRouted } from '@/__tests__/render-routed';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import ApartmentChargesPage from '@/pages/dashboard/charges/[apartmentId]/page';

vi.mock('@/components/pdf/download-charges-pdf-button', () => ({
  DownloadChargesPdfButton: () => <span>Pobierz PDF</span>,
}));

describe('ApartmentChargesPage', () => {
  it('shows the apartment heading and its charges', async () => {
    mockApiFetch({
      '/api/charges/apartments/apt-1': {
        body: {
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
        },
      },
    });

    await renderRouted(<ApartmentChargesPage />, {
      path: '/dashboard/charges/:apartmentId',
      address: '/dashboard/charges/apt-1',
    });

    expect(
      await screen.findByRole('heading', { name: /Testowa 1\/10/ })
    ).toBeInTheDocument();
    expect(screen.getAllByText('10,50 zł').length).toBeGreaterThan(0);
  });
});
