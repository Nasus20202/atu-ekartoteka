import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const replace = vi.hoisted(() => vi.fn());

vi.mock('@/platform/router/use-router', () => ({
  useRouter: () => ({ replace }),
}));
vi.mock('@/components/navigation/back-button', () => ({
  BackButton: () => <button type="button">Wstecz</button>,
}));
vi.mock('@/components/pdf/download-settlement-pdf-button', () => ({
  DownloadSettlementPdfButton: () => <span>Pobierz PDF</span>,
}));

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { renderRouted } from '@/__tests__/render-routed';
import { TenantSettlementsShell } from '@/components/settlements/tenant-settlements-shell';
import { resetAddressSearch } from '@/platform/router/address-search';

const APARTMENTS = [
  { value: 'a1', label: 'Lipowa 5/1' },
  { value: 'a2', label: 'Lipowa 5/2' },
];

const ADDRESS = '/dashboard/settlements/a1';

function renderShell(
  apartmentId: string,
  owner: string | null,
  apartments = APARTMENTS,
  address = ADDRESS
) {
  return renderRouted(
    <TenantSettlementsShell
      apartmentId={apartmentId}
      apartments={apartments}
      owner={owner}
      hoaName="Wspólnota Testowa"
      data={settlementsDto()}
    />,
    { path: ADDRESS, address }
  );
}

describe('TenantSettlementsShell', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    resetAddressSearch();
    window.history.replaceState(null, '', ADDRESS);
  });

  it('names the apartment and its owner under the title', async () => {
    await renderShell('a1', 'Kowalska Anna');

    expect(
      screen.getByRole('heading', { name: 'Rozliczenia' })
    ).toBeInTheDocument();
    expect(screen.getByText('Lipowa 5/1 · Kowalska Anna')).toBeInTheDocument();
  });

  it('chooses another apartment without carrying periods over', async () => {
    await renderShell('a1', null);

    await userEvent.click(screen.getByRole('button', { name: 'Lokal' }));
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'Lipowa 5/2' })
    );

    expect(replace).toHaveBeenCalledWith('/dashboard/settlements/a2', {
      scroll: false,
    });
  });

  it('offers no choice when there is one apartment', async () => {
    await renderShell('a1', null, APARTMENTS.slice(0, 1));

    expect(
      screen.queryByRole('button', { name: 'Lokal' })
    ).not.toBeInTheDocument();
    expect(screen.getByText('Lipowa 5/1')).toBeInTheDocument();
  });

  it('keeps the view when another apartment is opened', async () => {
    await renderShell('a1', null);
    await userEvent.click(screen.getByRole('tab', { name: 'Liczniki' }));

    expect(window.location.search).toContain('view=meters');

    await userEvent.click(screen.getByRole('button', { name: 'Lokal' }));
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'Lipowa 5/2' })
    );

    expect(replace).toHaveBeenLastCalledWith(
      '/dashboard/settlements/a2?view=meters',
      { scroll: false }
    );
  });

  it('opens the view named by the address', async () => {
    await renderShell('a1', null, APARTMENTS, `${ADDRESS}?view=annual`);

    expect(
      screen.getByRole('tab', { name: 'Koszty rzeczywiste' })
    ).toHaveAttribute('aria-selected', 'true');
  });
});
