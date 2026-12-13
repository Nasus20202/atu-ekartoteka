import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@/mutations/apartments/hoa', () => ({ renameHoa: vi.fn() }));

import { HoaListSection } from '@/components/apartments/hoa-list-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const HOA = {
  id: 'hoa-1',
  externalId: 'W001',
  name: 'Wspólnota Testowa',
  apartmentCount: 2,
  apartmentsDataDate: null,
  chargesDataDate: null,
  notificationsDataDate: null,
  createdAt: '2024-01-01T00:00:00.000Z',
  updatedAt: '2024-01-01T00:00:00.000Z',
};

describe('HoaListSection', () => {
  it('renders every HOA read by the API', async () => {
    const fetchMock = mockApiFetch({
      '/api/admin/hoa?search=': {
        body: { homeownersAssociations: [HOA] },
      },
    });

    render(
      <MemoryRouter>
        <HoaListSection />
      </MemoryRouter>
    );

    expect(await screen.findByText('Wspólnota Testowa')).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
