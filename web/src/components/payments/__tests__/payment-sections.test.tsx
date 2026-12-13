import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment } from '@/__tests__/fixtures';
import { PaymentApartmentSection } from '@/components/payments/payment-apartment-section';
import { PaymentDetailsHeader } from '@/components/payments/payment-details-header';
import { PaymentSummarySection } from '@/components/payments/payment-summary-section';
import { PaymentTableSection } from '@/components/payments/payment-table-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/components/pdf/download-payment-pdf-button', () => ({
  DownloadPaymentPdfButton: () => <span>Pobierz PDF</span>,
}));
vi.mock('@/platform/router/use-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}));

const DETAILS = {
  apartment: {
    id: 'apt-1',
    number: '10',
    address: 'Testowa',
    building: '1',
    owner: null,
    postalCode: '00-001',
    city: 'Warszawa',
    shareRatio: 0.5,
    homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
  },
  payment: createMockPayment({
    year: 2025,
    januaryPayments: '100',
    calculatedJanuaryCharges: '40',
    openingBalance: '10',
    calculatedClosingBalance: '70',
  }),
  paymentYears: [2025, 2024],
  cutoffPeriod: '202506',
};

function renderDetails() {
  return render(
    <MemoryRouter initialEntries={['/dashboard/payments/apt-1/2025']}>
      <Routes>
        <Route
          path="/dashboard/payments/:apartmentId/:year"
          element={
            <>
              <PaymentDetailsHeader />
              <PaymentSummarySection />
              <PaymentTableSection />
              <PaymentApartmentSection />
            </>
          }
        />
      </Routes>
    </MemoryRouter>
  );
}

describe('payment detail sections', () => {
  it('show the header, summary, table and apartment card of the read', async () => {
    mockApiFetch({
      '/api/payments/apartments/apt-1/2025': { body: DETAILS },
    });

    renderDetails();

    expect(
      await screen.findByRole('heading', { name: /Wpłaty - Testowa 1\/10/ })
    ).toBeInTheDocument();
    expect(screen.getByText('Podsumowanie roku 2025')).toBeInTheDocument();
    expect(
      screen.getByText('Wpłaty i naliczenia miesięczne')
    ).toBeInTheDocument();
    expect(screen.getByText('Dane lokalu')).toBeInTheDocument();
  });

  it('shares one request between the sections', async () => {
    const fetchMock = mockApiFetch({
      '/api/payments/apartments/apt-1/2025': { body: DETAILS },
    });

    renderDetails();

    await screen.findByText('Podsumowanie roku 2025');

    const detailCalls = fetchMock.mock.calls.filter(
      ([url]) => url === '/api/payments/apartments/apt-1/2025'
    );
    expect(detailCalls).toHaveLength(1);
  });
});
