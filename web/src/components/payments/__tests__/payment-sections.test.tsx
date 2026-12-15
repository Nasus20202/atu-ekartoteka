import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment, monthsOf } from '@/__tests__/fixtures';
import { renderRouted } from '@/__tests__/render-routed';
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
    monthPayments: monthsOf({ 0: '100' }),
    monthCharges: monthsOf({ 0: '40' }),
    openingBalance: '10',
    closingBalance: '70',
  }),
  paymentYears: [2025, 2024],
  cutoffPeriod: '202506',
};

async function renderDetails() {
  return await renderRouted(
    <>
      <PaymentDetailsHeader />
      <PaymentSummarySection />
      <PaymentTableSection />
      <PaymentApartmentSection />
    </>,
    {
      path: '/dashboard/payments/:apartmentId/:year',
      address: '/dashboard/payments/apt-1/2025',
    }
  );
}

describe('payment detail sections', () => {
  it('show the header, summary, table and apartment card of the read', async () => {
    mockApiFetch({
      '/api/payments/apartments/apt-1/2025': { body: DETAILS },
    });

    await renderDetails();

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

    await renderDetails();

    await screen.findByText('Podsumowanie roku 2025');

    const detailCalls = fetchMock.mock.calls.filter(
      ([url]) => url === '/api/payments/apartments/apt-1/2025'
    );
    expect(detailCalls).toHaveLength(1);
  });
});
