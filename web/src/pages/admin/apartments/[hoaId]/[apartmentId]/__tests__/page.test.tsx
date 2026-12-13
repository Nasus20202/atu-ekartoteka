import { screen } from '@testing-library/react';
import { use } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { renderSuspended } from '@/__tests__/render-suspended';
import ApartmentDetailsPage from '@/pages/admin/apartments/[hoaId]/[apartmentId]/page';

const pending = vi.hoisted(() => ({ section: false }));

vi.mock('@/components/apartments/apartment-details-section', () => ({
  ApartmentDetailsSection: () => {
    if (pending.section) use(new Promise<never>(() => {}));
    return <div>details-loaded</div>;
  },
}));

describe('ApartmentDetailsPage', () => {
  it('renders the details when they are ready', async () => {
    pending.section = false;
    await renderSuspended(<ApartmentDetailsPage />);

    expect(screen.getByText('details-loaded')).toBeInTheDocument();
  });

  it('shows a skeleton while the details load', async () => {
    pending.section = true;
    await renderSuspended(<ApartmentDetailsPage />);

    expect(screen.queryByText('details-loaded')).not.toBeInTheDocument();
    expect(
      screen.getByTestId('apartment-details-skeleton')
    ).toBeInTheDocument();
  });
});
