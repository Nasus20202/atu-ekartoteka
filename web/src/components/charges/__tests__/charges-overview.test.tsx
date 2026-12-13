import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { createMockCharge } from '@/__tests__/fixtures';
import { renderRouted } from '@/__tests__/render-routed';
import { ChargesOverview } from '@/components/charges/charges-overview';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const APARTMENT = {
  id: 'apt-1',
  number: '10',
  address: 'Testowa',
  building: '1',
  owner: null,
  postalCode: '00-001',
  city: 'Warszawa',
  shareRatio: null,
  homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
  charges: [createMockCharge()],
};

describe('ChargesOverview', () => {
  it('shows the charges grouped by period with a fade-in', async () => {
    mockApiFetch({
      '/api/charges/overview': { body: { apartments: [APARTMENT] } },
    });

    await renderRouted(<ChargesOverview />);

    expect(await screen.findByText('Styczeń 2025')).toBeInTheDocument();
    expect(screen.getAllByText('10,50 zł').length).toBeGreaterThan(0);
  });

  it('shows the empty state without charges', async () => {
    mockApiFetch({
      '/api/charges/overview': {
        body: { apartments: [{ ...APARTMENT, charges: [] }] },
      },
    });

    await renderRouted(<ChargesOverview />);

    expect(
      await screen.findByText(
        'Nie znaleziono żadnych naliczeń dla Twoich mieszkań.'
      )
    ).toBeInTheDocument();
  });

  it('goes to the dashboard when the account is not approved', async () => {
    mockApiFetch({
      '/api/charges/overview': {
        status: 403,
        body: { error: 'Brak uprawnień' },
      },
    });

    await renderRouted(<ChargesOverview />, {
      path: '/dashboard/charges',
      address: '/dashboard/charges',
      routes: {
        '/dashboard': <p>Panel</p>,
      },
    });

    expect(await screen.findByText('Panel')).toBeInTheDocument();
  });
});
