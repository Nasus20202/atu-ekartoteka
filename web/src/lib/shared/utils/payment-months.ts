import {
  type Decimal,
  type DecimalLike,
  toDecimal,
} from '@/lib/shared/utils/decimal';
import { monthIndexToPeriod } from '@/lib/shared/utils/period';
import { sumDecimals } from '@/lib/shared/utils/sum';

type NonEmptyMonth = {
  monthIndex: number;
  charges: Decimal;
  payments: Decimal;
};

/** The twelve monthly figures of a payment, January first. */
export type PaymentMonthFieldsLike = {
  monthPayments: readonly DecimalLike[];
  monthCharges: readonly DecimalLike[];
};

export function getNonEmptyMonths<T extends PaymentMonthFieldsLike>(
  payment: T,
  maxPeriod?: string | null
): NonEmptyMonth[] {
  return payment.monthPayments.flatMap((paymentValue, monthIndex) => {
    const payments = toDecimal(paymentValue);
    const charges = toDecimal(payment.monthCharges[monthIndex]);

    if (payments.isZero() && charges.isZero()) {
      return [];
    }

    const year = 'year' in payment ? (payment as { year: number }).year : 0;
    const period = monthIndexToPeriod(year, monthIndex);

    if (maxPeriod && period > maxPeriod) {
      return [];
    }

    return [{ monthIndex, charges, payments }];
  });
}

type PaymentTotals = {
  yearPayments: Decimal;
  yearCharges: Decimal;
  totalPayments: Decimal;
  totalCharges: Decimal;
};

export function getPaymentTotals(
  payment: PaymentMonthFieldsLike &
    Record<'openingSurplus' | 'openingDebt', DecimalLike>
): PaymentTotals {
  const yearPayments = sumDecimals(payment.monthPayments);
  const yearCharges = sumDecimals(payment.monthCharges);

  return {
    yearPayments,
    yearCharges,
    totalPayments: yearPayments.plus(toDecimal(payment.openingSurplus)),
    totalCharges: yearCharges.plus(toDecimal(payment.openingDebt)),
  };
}
