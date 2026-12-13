import { describe, expect, it } from 'vitest';

import {
  createMockChargeNotification,
  createMockPayment,
} from '@/__tests__/fixtures';
import { getSeriesColor } from '@/components/charts/chart-colors';
import type {
  ChargeTotals,
  DashboardApartment,
} from '@/lib/dashboard/types/dashboard';
import {
  buildApartmentBalances,
  buildDashboardNotifications,
  getPeriodTotal,
  withMonthlyCharges,
} from '@/pages/dashboard/dashboard-data';

const hoa = {
  id: 'hoa-1',
  name: 'Wspólnota 1',
  header: 'Nagłówek',
  footer: 'Stopka',
};

function makeApartment(
  overrides: Partial<DashboardApartment> = {}
): DashboardApartment {
  return {
    id: 'apt-1',
    number: '10',
    address: 'Testowa',
    building: '1',
    owner: null,
    postalCode: null,
    city: null,
    shareRatio: null,
    chargeNotifications: [],
    payments: [],
    homeownersAssociation: hoa,
    ...overrides,
  } as DashboardApartment;
}

describe('getPeriodTotal', () => {
  const totals: ChargeTotals = {
    current: { period: '202501', count: 3, total: '450' },
    previous: { period: '202412', count: 1, total: '10' },
  };

  it('returns the count and total stored for the period', () => {
    expect(getPeriodTotal(totals, '202501')).toEqual({
      period: '202501',
      count: 3,
      total: '450',
    });
  });

  it('returns zero for a period without charges', () => {
    const total = getPeriodTotal(totals, '202411');

    expect(total.count).toBe(0);
    expect(total.total).toBe('0');
  });
});

describe('withMonthlyCharges', () => {
  it('attaches each apartment monthly sums as charge rows', () => {
    const monthly = [
      {
        apartmentId: 'apt-1',
        charges: [{ period: '202501', totalAmount: '120' }],
      },
    ];

    const [withCharges, withoutCharges] = withMonthlyCharges(
      [makeApartment(), makeApartment({ id: 'apt-2' })],
      monthly
    );

    expect(withCharges.charges).toEqual([
      { period: '202501', totalAmount: '120' },
    ]);
    expect(withoutCharges.charges).toEqual([]);
  });
});

describe('buildDashboardNotifications', () => {
  it('stringifies decimals and adds apartment and HOA details', () => {
    const [notification] = buildDashboardNotifications([
      makeApartment({
        chargeNotifications: [createMockChargeNotification()],
      }),
    ]);

    expect(notification).toMatchObject({
      quantity: '2',
      unitPrice: '12.5',
      totalAmount: '25',
      apartmentNumber: '10',
      apartmentAddress: 'Testowa 1/10',
      hoaId: 'hoa-1',
      hoaName: 'Wspólnota 1',
      hoaHeader: 'Nagłówek',
      hoaFooter: 'Stopka',
    });
  });

  it('collapses the gap left by a missing building', () => {
    const [notification] = buildDashboardNotifications([
      makeApartment({
        building: null,
        chargeNotifications: [createMockChargeNotification()],
      }),
    ]);

    expect(notification.apartmentAddress).toBe('Testowa /10');
  });

  it('uses null HOA fields when the apartment has no HOA', () => {
    const [notification] = buildDashboardNotifications([
      makeApartment({
        homeownersAssociation: null,
        chargeNotifications: [createMockChargeNotification()],
      }),
    ]);

    expect(notification).toMatchObject({
      hoaId: null,
      hoaName: null,
      hoaHeader: null,
      hoaFooter: null,
    });
  });
});

describe('buildApartmentBalances', () => {
  it('returns the latest closing balance and link for every apartment', () => {
    const balances = buildApartmentBalances(
      [
        makeApartment({
          payments: [
            createMockPayment({
              year: 2025,
              calculatedClosingBalance: '-4',
            }),
            createMockPayment({ year: 2024 }),
          ],
        }),
        makeApartment({
          id: 'apt-2',
          number: '11',
          homeownersAssociation: null,
          payments: [createMockPayment({ calculatedClosingBalance: '3' })],
        }),
      ],
      '202512'
    );

    expect(
      balances.map((balance) => [
        balance.apartmentId,
        balance.apartmentLabel,
        balance.hoaName,
        balance.closingBalance.toString(),
        balance.href,
      ])
    ).toEqual([
      [
        'apt-1',
        'Testowa 1/10',
        'Wspólnota 1',
        '-4',
        '/dashboard/payments/apt-1/2025',
      ],
      ['apt-2', 'Testowa 1/11', null, '3', '/dashboard/payments/apt-2/2024'],
    ]);
  });

  it('builds the monthly balance history for each apartment', () => {
    const [balance] = buildApartmentBalances(
      [
        makeApartment({
          payments: [
            createMockPayment({
              year: 2025,
              openingBalance: '10',
              calculatedJanuaryCharges: '30',
            }),
          ],
        }),
      ],
      '202502'
    );

    expect(balance.history.map((datum) => datum.balance)).toEqual([-20, -20]);
  });

  it('skips apartments without payments but keeps their color slot', () => {
    const balances = buildApartmentBalances(
      [makeApartment(), makeApartment({ payments: [createMockPayment()] })],
      '202501'
    );

    expect(balances.map((balance) => balance.color)).toEqual([
      getSeriesColor(1),
    ]);
  });
});
