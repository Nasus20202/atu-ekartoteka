import { describe, expect, it } from 'vitest';

import { createMockCharge } from '@/__tests__/fixtures';
import {
  type ApartmentWithCharges,
  getSortedPeriods,
  groupApartmentChargesByPeriod,
  groupChargesByPeriod,
  toActivePeriod,
} from '@/pages/dashboard/charges/charges-by-period';

function makeApartment(
  overrides: Partial<ApartmentWithCharges> = {}
): ApartmentWithCharges {
  return {
    id: 'apt-1',
    number: '10',
    address: 'Testowa',
    building: '1',
    owner: null,
    postalCode: null,
    city: null,
    shareRatio: null,
    charges: [],
    homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
    ...overrides,
  } as ApartmentWithCharges;
}

describe('groupApartmentChargesByPeriod', () => {
  it('groups charges by period and apartment across apartments', () => {
    const grouped = groupApartmentChargesByPeriod([
      makeApartment({
        charges: [createMockCharge({ period: '202501', id: 'c1' })],
      }),
      makeApartment({
        id: 'apt-2',
        number: '11',
        charges: [
          createMockCharge({
            period: '202501',
            id: 'c2',
            apartmentId: 'apt-2',
          }),
          createMockCharge({
            period: '202502',
            id: 'c3',
            apartmentId: 'apt-2',
          }),
        ],
      }),
    ]);

    expect(Object.keys(grouped).sort()).toEqual(['202501', '202502']);
    expect(grouped['202501']).toHaveLength(2);
    expect(grouped['202501'][0]).toMatchObject({
      apartmentId: 'apt-1',
      apartmentAddress: 'Testowa 1/10',
      hoaName: 'Wspólnota 1',
    });
    expect(grouped['202501'][0].charges[0]).toMatchObject({
      id: 'c1',
      totalAmount: '10.5',
    });
  });
});

describe('groupChargesByPeriod', () => {
  it('groups one apartment charges by period', () => {
    const grouped = groupChargesByPeriod([
      createMockCharge({ id: 'c1' }),
      createMockCharge({ id: 'c2', period: '202502' }),
    ]);

    expect(grouped['202501']).toHaveLength(1);
    expect(grouped['202502']).toHaveLength(1);
  });
});

describe('getSortedPeriods and toActivePeriod', () => {
  it('sorts periods newest first', () => {
    expect(getSortedPeriods({ '202501': [], '202502': [] })).toEqual([
      '202502',
      '202501',
    ]);
  });

  it('converts the YYYY-MM month param to a period', () => {
    expect(toActivePeriod('2025-01')).toBe('202501');
    expect(toActivePeriod(undefined)).toBeNull();
  });
});
