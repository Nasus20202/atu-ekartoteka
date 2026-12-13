import { screen } from '@testing-library/react';
import { use } from 'react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { renderSuspended } from '@/__tests__/render-suspended';
import HoaApartmentsPage from '@/pages/admin/apartments/[hoaId]/page';

const pending = vi.hoisted(() => ({ section: false }));

vi.mock('@/components/apartments/hoa-apartments-section', () => ({
  HoaApartmentsSection: ({ hoaId }: { hoaId: string }) => {
    if (pending.section) use(new Promise<never>(() => {}));
    return <div>apartments-loaded {hoaId}</div>;
  },
}));

async function renderPage() {
  return renderSuspended(
    <MemoryRouter initialEntries={['/admin/apartments/hoa-1']}>
      <Routes>
        <Route
          path="/admin/apartments/:hoaId"
          element={<HoaApartmentsPage />}
        />
      </Routes>
    </MemoryRouter>
  );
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
