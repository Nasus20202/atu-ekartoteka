import { screen } from '@testing-library/react';
import { use } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import HoaApartmentsPage from '@/pages/admin/apartments/[hoaId]/page';

const pending = vi.hoisted(() => ({ section: false }));

vi.mock('@/components/apartments/hoa-apartments-section', () => ({
  HoaApartmentsSection: ({ hoaId }: { hoaId: string }) => {
    if (pending.section) use(new Promise<never>(() => {}));
    return <div>apartments-loaded {hoaId}</div>;
  },
}));

async function renderPage() {
  return renderRouted(<HoaApartmentsPage />, {
    path: '/admin/apartments/:hoaId',
    address: '/admin/apartments/hoa-1',
  });
}

describe('HoaApartmentsPage', () => {
  it('renders the list when its data is ready', async () => {
    pending.section = false;
    await renderPage();

    expect(screen.getByText('apartments-loaded hoa-1')).toBeInTheDocument();
  });

  it('shows a skeleton while the list loads', async () => {
    pending.section = true;
    await renderPage();

    expect(screen.queryByText(/apartments-loaded/)).not.toBeInTheDocument();
    expect(screen.getByTestId('apartment-list-skeleton')).toBeInTheDocument();
  });
});
