import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment, monthsOf } from '@/__tests__/fixtures';
import { renderRouted } from '@/__tests__/render-routed';
import {
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';
import PaymentDetailsPage from '@/pages/dashboard/payments/[apartmentId]/[year]/page';

vi.mock('@/components/pdf/download-payment-pdf-button', () => ({
  DownloadPaymentPdfButton: () => <span>Pobierz PDF</span>,
}));
vi.mock('@/platform/router/use-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), back: vi.fn() }),
}));

describe('PaymentDetailsPage', () => {
  it('shows every section of the payment detail', async () => {
    mockApiFetch({
      '/api/payments/apartments/apt-1/2025': {
        body: {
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
          }),
          paymentYears: [2025],
          cutoffPeriod: '202506',
        },
      },
    });

    await renderRouted(<PaymentDetailsPage />, {
      path: '/dashboard/payments/:apartmentId/:year',
      address: '/dashboard/payments/apt-1/2025',
    });

    expect(
      await screen.findByRole('heading', { name: /Wpłaty - Testowa 1\/10/ })
    ).toBeInTheDocument();
    expect(screen.getByText('Podsumowanie roku 2025')).toBeInTheDocument();
    expect(screen.getByText('Dane lokalu')).toBeInTheDocument();
  });

  it('redirects to the dashboard when the read is forbidden', async () => {
    mockApiFetch({
      '/api/payments/apartments/apt-1/2025': {
        status: 403,
        body: { message: 'Forbidden' },
      },
    });

    await renderRouted(<PaymentDetailsPage />, {
      path: '/dashboard/payments/:apartmentId/:year',
      address: '/dashboard/payments/apt-1/2025',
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
        '/api/payments/apartments/apt-1/2025': {
          status,
          body: { message: 'boom' },
        },
      });

      await renderRouted(
        <SectionBoundary>
          <PaymentDetailsPage />
        </SectionBoundary>,
        { path: '/dashboard/payments/apt-1/2025' }
      );

      expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
    }
  );

  it('shows the boundary for an unreadable year', async () => {
    mockApiFetch({});

    await renderRouted(
      <SectionBoundary>
        <PaymentDetailsPage />
      </SectionBoundary>,
      { path: '/dashboard/payments/apt-1/abc' }
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('renders the apartment card with empty fields when the address is missing', async () => {
    mockApiFetch({
      '/api/payments/apartments/apt-1/2025': {
        body: {
          apartment: {
            id: 'apt-1',
            number: '10',
            address: null,
            building: '1',
            owner: null,
            postalCode: null,
            city: null,
            shareRatio: null,
            homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
          },
          payment: createMockPayment({
            year: 2025,
            monthPayments: monthsOf({ 0: '100' }),
          }),
          paymentYears: [2025],
          cutoffPeriod: '202506',
        },
      },
    });

    await renderRouted(<PaymentDetailsPage />, {
      path: '/dashboard/payments/:apartmentId/:year',
      address: '/dashboard/payments/apt-1/2025',
    });

    expect(await screen.findByText('Dane lokalu')).toBeInTheDocument();
  });
});
