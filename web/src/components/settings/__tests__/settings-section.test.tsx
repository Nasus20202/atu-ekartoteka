import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { SettingsSection } from '@/components/settings/settings-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const SETTINGS_PATH = '/api/admin/settings';

vi.mock('@/components/providers/confirm-dialog', () => ({
  useConfirm: () => vi.fn(),
}));

async function show(
  routes: Record<string, { body: unknown; status?: number }>
) {
  const fetchMock = mockApiFetch(routes);
  await renderRouted(<SettingsSection />, {
    path: '/admin/settings',
    address: '/admin/settings',
    routes: {
      '/dashboard': <div>dashboard</div>,
    },
  });
  return fetchMock;
}

describe('SettingsSection', () => {
  it('renders the form with the stored value', async () => {
    await show({
      [SETTINGS_PATH]: {
        body: { tenantHistoryYearsBack: 4, privacyPolicy: null },
      },
    });

    expect(
      await screen.findByLabelText(
        'Liczba poprzednich lat widocznych dla mieszkańców'
      )
    ).toHaveValue(4);
  });

  it('shows the stored policy as published', async () => {
    await show({
      [SETTINGS_PATH]: {
        body: { tenantHistoryYearsBack: 4, privacyPolicy: '# Polityka' },
      },
    });

    expect(await screen.findByText('Opublikowana')).toBeInTheDocument();
  });

  it('shows an unpublished policy when none is stored', async () => {
    await show({
      [SETTINGS_PATH]: {
        body: { tenantHistoryYearsBack: 4, privacyPolicy: null },
      },
    });

    expect(await screen.findByText('Nieopublikowana')).toBeInTheDocument();
  });

  it('redirects to the dashboard when the API refuses', async () => {
    await show({
      [SETTINGS_PATH]: { body: { error: 'Forbidden' }, status: 403 },
    });

    expect(await screen.findByText('dashboard')).toBeInTheDocument();
  });
});
