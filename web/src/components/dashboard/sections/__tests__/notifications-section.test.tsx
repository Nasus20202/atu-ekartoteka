import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { NotificationsSection } from '@/components/dashboard/sections/notifications-section';
import {
  APPROVED_ACCOUNT,
  DASHBOARD_USER,
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

describe('NotificationsSection', () => {
  it('shows the notifications with a fade-in for an approved account', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/user': { body: DASHBOARD_USER },
    });

    render(
      <SectionBoundary>
        <NotificationsSection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Powiadomienia')).toBeInTheDocument();
    expect(screen.getByText('Łączna kwota do zapłaty')).toBeInTheDocument();
  });

  it('hides itself for a pending account', async () => {
    mockApiFetch({
      '/api/account/me': {
        body: { ...APPROVED_ACCOUNT, status: 'PENDING' },
      },
      '/api/dashboard/user': { body: DASHBOARD_USER },
    });

    const { container } = render(
      <SectionBoundary>
        <NotificationsSection />
      </SectionBoundary>
    );

    expect(container.textContent).toBe('');
  });

  it('hides itself without a dashboard user', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/user': { status: 404, body: {} },
    });

    const { container } = render(
      <SectionBoundary>
        <NotificationsSection />
      </SectionBoundary>
    );

    expect(container.textContent).toBe('');
  });

  it.each([['/api/account/me'], ['/api/dashboard/user']])(
    'shows the boundary when %s fails',
    async (path) => {
      mockApiFetch({
        '/api/account/me': { body: APPROVED_ACCOUNT },
        '/api/dashboard/user': { body: DASHBOARD_USER },
        [path]: { status: 500, body: { message: 'boom' } },
      });

      render(
        <SectionBoundary>
          <NotificationsSection />
        </SectionBoundary>
      );

      expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
    }
  );

  it('renders nothing when the user read answers 404', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
    });

    const { container } = render(
      <SectionBoundary>
        <NotificationsSection />
      </SectionBoundary>
    );

    await vi.waitFor(() =>
      expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument()
    );
    expect(container.textContent).toBe('');
  });

  it('renders nothing without notifications', async () => {
    mockApiFetch({
      '/api/account/me': { body: APPROVED_ACCOUNT },
      '/api/dashboard/user': {
        body: {
          ...DASHBOARD_USER,
          apartments: [
            {
              ...DASHBOARD_USER.apartments[0],
              chargeNotifications: [],
              payments: [],
            },
          ],
        },
      },
    });

    const { container } = render(
      <SectionBoundary>
        <NotificationsSection />
      </SectionBoundary>
    );

    await vi.waitFor(() =>
      expect(screen.queryByText('Błąd sekcji')).not.toBeInTheDocument()
    );
    expect(container.textContent).toBe('');
  });
});
