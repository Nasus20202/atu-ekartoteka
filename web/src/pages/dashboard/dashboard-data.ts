import { getBalanceHistory } from '@/components/charts/balance-history-data';
import { getSeriesColor } from '@/components/charts/chart-colors';
import type { ApartmentBalance } from '@/components/dashboard/payments-summary-card';
import type {
  ChargeTotals,
  DashboardApartment,
  MonthlyCharges,
  PeriodChargeTotal,
} from '@/lib/dashboard/types/dashboard';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import { getPaymentYearHref } from '@/lib/shared/utils/dashboard-links';
import { toDecimal } from '@/lib/shared/utils/decimal';

const EMPTY_PERIOD_TOTAL: PeriodChargeTotal = {
  period: '',
  count: 0,
  total: '0',
};

/** The total of one period, or zero when the server sent none for it. */
export function getPeriodTotal(
  totals: ChargeTotals,
  period: string
): PeriodChargeTotal {
  if (totals.current.period === period) return totals.current;
  if (totals.previous.period === period) return totals.previous;
  return { ...EMPTY_PERIOD_TOTAL, period };
}

// Trend input: each apartment's monthly charge sums, as charge-like rows.
export function withMonthlyCharges(
  apartments: DashboardApartment[],
  monthlyCharges: MonthlyCharges
) {
  const byApartment = new Map(
    monthlyCharges.map((entry) => [entry.apartmentId, entry.charges])
  );

  return apartments.map((apartment) => ({
    ...apartment,
    charges: byApartment.get(apartment.id) ?? [],
  }));
}

export function buildDashboardNotifications(apartments: DashboardApartment[]) {
  return apartments.flatMap((apt) =>
    apt.chargeNotifications.map((n) => ({
      ...n,
      quantity: toDecimal(n.quantity).toString(),
      unitPrice: toDecimal(n.unitPrice).toString(),
      totalAmount: toDecimal(n.totalAmount).toString(),
      apartmentNumber: apt.number,
      apartmentAddress: formatApartmentLabel(apt),
      hoaId: apt.homeownersAssociation?.id ?? null,
      hoaName: apt.homeownersAssociation?.name ?? null,
      hoaHeader: apt.homeownersAssociation?.header ?? null,
      hoaFooter: apt.homeownersAssociation?.footer ?? null,
    }))
  );
}

export function buildApartmentBalances(
  apartments: DashboardApartment[],
  endPeriod: string
): ApartmentBalance[] {
  return apartments.flatMap((apt, index) => {
    const latestPayment = apt.payments[0];

    if (!latestPayment) {
      return [];
    }

    return [
      {
        apartmentId: apt.id,
        apartmentLabel: formatApartmentLabel(apt),
        hoaName: apt.homeownersAssociation?.name ?? null,
        closingBalance: toDecimal(latestPayment.calculatedClosingBalance),
        href: getPaymentYearHref(apt.id, latestPayment.year),
        color: getSeriesColor(index),
        history: getBalanceHistory(apt.payments, endPeriod),
      },
    ];
  });
}
