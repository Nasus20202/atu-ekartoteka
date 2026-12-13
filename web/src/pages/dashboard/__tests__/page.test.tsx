import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import {
  APPROVED_ACCOUNT,
  DASHBOARD_CONTEXT,
  DASHBOARD_USER,
  mockApiFetch,
} from '@/pages/dashboard/__tests__/mock-api';
import DashboardPage from '@/pages/dashboard/page';

vi.mock('@/platform/router/use-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), back: vi.fn() }),
}));

describe('DashboardPage', () => {
  it('streams every section behind its skeleton', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
      '/api/dashboard/charge-totals': {
        body: {
          current: { period: '202506', count: 0, total: '0' },
          previous: { period: '202505', count: 0, total: '0' },
        },
      },
      '/api/dashboard/monthly-charges': { body: [] },
      '/api/dashboard/votings': { body: [] },
    });

    render(
      <MemoryRouter>
        <DashboardPage />
      </MemoryRouter>
    );

    expect(
      await screen.findByRole('heading', { name: 'Witaj, Jan Kowalski!' })
    ).toBeInTheDocument();
    expect(screen.getByText('Powiadomienia')).toBeInTheDocument();
  });
});
