import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { ChargesSection } from '@/components/dashboard/sections/charges-section';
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

function routes(overrides: Record<string, unknown> = {}) {
  return {
    '/api/account/me': { body: APPROVED_ACCOUNT },
    '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
    '/api/dashboard/user': { body: DASHBOARD_USER },
    '/api/dashboard/charge-totals': {
      body: {
        current: { period: '202506', count: 2, total: '150' },
        previous: { period: '202505', count: 1, total: '50' },
      },
    },
    '/api/dashboard/monthly-charges': {
      body: [
        {
          apartmentId: 'apt-1',
          charges: [{ period: '202506', totalAmount: '150' }],
        },
      ],
    },
    ...overrides,
  };
}

describe('ChargesSection', () => {
  it('shows the current and previous month totals for an approved account', async () => {
    mockApiFetch(routes());

    render(
      <MemoryRouter>
        <SectionBoundary>
          <ChargesSection />
        </SectionBoundary>
      </MemoryRouter>
    );

    expect(await screen.findByText('Naliczenia')).toBeInTheDocument();
    expect(screen.getByText('150,00 zł')).toBeInTheDocument();
  });

  it('hides itself without apartments', async () => {
    mockApiFetch(
      routes({
        '/api/dashboard/user': {
          body: { ...DASHBOARD_USER, apartments: [] },
        },
      })
    );

    const { container } = render(
      <MemoryRouter>
        <SectionBoundary>
          <ChargesSection />
        </SectionBoundary>
      </MemoryRouter>
    );

    expect(container.querySelector('a[href="/dashboard/charges"]')).toBeNull();
  });

  it.each([
    ['/api/dashboard/context'],
    ['/api/dashboard/user'],
    ['/api/dashboard/charge-totals'],
    ['/api/dashboard/monthly-charges'],
  ])('shows the boundary when %s fails', async (path) => {
    mockApiFetch(
      routes({ [path]: { status: 500, body: { message: 'boom' } } })
    );

    render(
      <MemoryRouter>
        <SectionBoundary>
          <ChargesSection />
        </SectionBoundary>
      </MemoryRouter>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('renders the summary when the monthly read answers 404', async () => {
    const monthly = routes()['/api/dashboard/monthly-charges'];
    void monthly;
    mockApiFetch({
      ...routes(),
      '/api/dashboard/monthly-charges': { status: 404, body: {} },
      '/api/dashboard/user': { body: DASHBOARD_USER },
    });

    render(
      <MemoryRouter>
        <SectionBoundary>
          <ChargesSection />
        </SectionBoundary>
      </MemoryRouter>
    );

    expect(await screen.findByText('Naliczenia')).toBeInTheDocument();
    expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument();
  });
});
