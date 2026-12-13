import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment } from '@/__tests__/fixtures';
import { PaymentsOverview } from '@/components/payments/payments-overview';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/components/pdf/download-payment-pdf-button', () => ({
  DownloadPaymentPdfButton: () => <span>Pobierz PDF</span>,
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
  payments: [createMockPayment({ year: 2025 })],
};

describe('PaymentsOverview', () => {
  it('lists every payment year of every apartment', async () => {
    mockApiFetch({
      '/api/payments/overview': { body: { apartments: [APARTMENT] } },
    });

    render(
      <MemoryRouter>
        <PaymentsOverview />
      </MemoryRouter>
    );

    expect(await screen.findByText('Rok 2025')).toBeInTheDocument();
    expect(screen.getByText('Testowa 1/10')).toBeInTheDocument();
  });

  it('shows the empty state without payments', async () => {
    mockApiFetch({
      '/api/payments/overview': {
        body: { apartments: [{ ...APARTMENT, payments: [] }] },
      },
    });

    render(
      <MemoryRouter>
        <PaymentsOverview />
      </MemoryRouter>
    );

    expect(
      await screen.findByText('Brak danych o wpłatach')
    ).toBeInTheDocument();
  });

  it('goes to the dashboard when the account is not approved', async () => {
    mockApiFetch({
      '/api/payments/overview': {
        status: 403,
        body: { error: 'Brak uprawnień' },
      },
    });

    render(
      <MemoryRouter initialEntries={['/dashboard/payments']}>
        <Routes>
          <Route path="/dashboard" element={<p>Panel</p>} />
          <Route path="/dashboard/payments" element={<PaymentsOverview />} />
        </Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText('Panel')).toBeInTheDocument();
  });
});
