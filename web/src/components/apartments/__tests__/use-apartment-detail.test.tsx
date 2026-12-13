import { waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { settlementsDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { renderRoutedHook } from '@/__tests__/render-routed';
import { useApartmentDetail } from '@/components/apartments/use-apartment-detail';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

describe('useApartmentDetail', () => {
  it('reads the detail with its settlements in one request', async () => {
    const fetchMock = mockApiFetch({
      '/api/admin/apartments/hoa-1/apt-1?year=r1': {
        body: { id: 'apt-1', settlements: settlementsDto() },
      },
    });

    const { result } = await renderRoutedHook(() => useApartmentDetail(), {
      path: '/admin/apartments/:hoaId/:apartmentId',
      address: '/admin/apartments/hoa-1/apt-1?year=r1',
    });

    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.apartment).toEqual({ id: 'apt-1' });
    expect(result.current.settlements?.annualPeriods).toHaveLength(
      settlementsDto().annualPeriods.length
    );
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls.map((call) => call[0])).toEqual([
      '/api/admin/apartments/hoa-1/apt-1?year=r1',
    ]);
  });
});
