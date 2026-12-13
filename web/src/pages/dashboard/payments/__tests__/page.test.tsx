import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment } from '@/__tests__/fixtures';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import PaymentsPage from '@/pages/dashboard/payments/page';

vi.mock('@/components/pdf/download-payment-pdf-button', () => ({
  DownloadPaymentPdfButton: () => <span>Pobierz PDF</span>,
}));

describe('PaymentsPage', () => {
  it('shows the heading and the payment years', async () => {
    mockApiFetch({
      '/api/payments/overview': {
        body: {
          apartments: [
            {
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
            },
          ],
        },
      },
    });

    render(
      <MemoryRouter>
        <PaymentsPage />
      </MemoryRouter>
    );

    expect(screen.getByRole('heading', { name: 'Wpłaty' })).toBeInTheDocument();
    expect(await screen.findByText('Rok 2025')).toBeInTheDocument();
  });
});
