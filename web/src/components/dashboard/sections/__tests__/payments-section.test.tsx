import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createMockPayment } from '@/__tests__/fixtures';
import { PaymentsSection } from '@/components/dashboard/sections/payments-section';
import {
  APPROVED_ACCOUNT,
  DASHBOARD_CONTEXT,
  DASHBOARD_USER,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

vi.mock('@/platform/router/use-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}));

describe('PaymentsSection', () => {
  it('shows the closing balance for an approved account', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
      '/api/dashboard/user': {
        body: {
          ...DASHBOARD_USER,
          apartments: [
            {
              ...DASHBOARD_USER.apartments[0],
              payments: [
                createMockPayment({
                  year: 2025,
                  calculatedClosingBalance: '-40',
                }),
              ],
            },
          ],
        },
      },
    });

    render(
      <SectionBoundary>
        <PaymentsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Saldo wpłat')).toBeInTheDocument();
  });

  it('hides itself without payments', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
    });

    const { container } = render(
      <SectionBoundary>
        <PaymentsSection />
      </SectionBoundary>
    );

    expect(container.textContent).toBe('');
  });

  it.each([
    ['/api/account/me'],
    ['/api/dashboard/user'],
    ['/api/dashboard/context'],
  ])('shows the boundary when %s fails', async (path) => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
      [path]: { status: 500, body: { message: 'boom' } },
    });

    render(
      <SectionBoundary>
        <PaymentsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('renders nothing when the user read answers 404', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
    });

    const { container } = render(
      <SectionBoundary>
        <PaymentsSection />
      </SectionBoundary>
    );

    await vi.waitFor(() =>
      expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument()
    );
    expect(container.textContent).toBe('');
  });
});
