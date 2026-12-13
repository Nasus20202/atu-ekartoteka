import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { AccountStatusSection } from '@/components/dashboard/sections/account-status-section';
import {
  APPROVED_ACCOUNT,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

describe('AccountStatusSection', () => {
  it('shows the account status with a fade-in', async () => {
    mockApiFetch({
      '/api/account/me': {
        body: { ...APPROVED_ACCOUNT, status: 'PENDING' },
      },
    });

    render(
      <SectionBoundary>
        <AccountStatusSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Status konta')).toBeInTheDocument();
    expect(screen.getByText('Oczekujący')).toBeInTheDocument();
  });

  it('renders nothing without an account', async () => {
    mockApiFetch({ '/api/account/me': { status: 401, body: {} } });

    const { container } = render(
      <SectionBoundary>
        <AccountStatusSection />
      </SectionBoundary>
    );

    expect(container.textContent).toBe('');
  });

  it('shows the boundary when the account read fails', async () => {
    mockApiFetch({
      '/api/account/me': { status: 500, body: { message: 'boom' } },
    });

    render(
      <SectionBoundary>
        <AccountStatusSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });
});
