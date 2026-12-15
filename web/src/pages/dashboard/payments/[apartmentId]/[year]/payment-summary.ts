import { type DecimalLike, toDecimal } from '@/lib/shared/utils/decimal';
import { sumDecimals } from '@/lib/shared/utils/sum';

const MIN_PAYMENT_YEAR = 1900;
const MAX_PAYMENT_YEAR = 2100;

type PaymentAmounts = {
  monthPayments: readonly DecimalLike[];
  monthCharges: readonly DecimalLike[];
  openingBalance: DecimalLike;
  closingBalance: DecimalLike;
};

export function parsePaymentYear(year: string): number | null {
  const yearNumber = parseInt(year, 10);
  if (
    isNaN(yearNumber) ||
    yearNumber < MIN_PAYMENT_YEAR ||
    yearNumber > MAX_PAYMENT_YEAR
  ) {
    return null;
  }
  return yearNumber;
}

export function getPaymentSummary(payment: PaymentAmounts) {
  return {
    totalPayments: sumDecimals(payment.monthPayments),
    totalCharges: sumDecimals(payment.monthCharges),
    openingBalance: toDecimal(payment.openingBalance),
    closingBalance: toDecimal(payment.closingBalance),
  };
}
