/**
 * A payment as the SPA receives it: amounts are decimal strings, the derived
 * figures (monthly charges, closing balance) come from the server, the legacy
 * fields are not part of the payload.
 */

import { Decimal } from 'decimal.js';

import {
  CALCULATED_CHARGE_FIELD_KEYS,
  PAYMENT_MONTH_FIELD_KEYS,
} from '@/lib/shared/utils/payment-months';

/** A payment as the browser receives it (`payments.Dto` in Go); dates are ISO strings. */
export type Payment = {
  id: string;
  apartmentId: string;
  year: number;
  dateFrom: string;
  dateTo: string;
  openingBalance: string;
  calculatedClosingBalance: string;
  openingDebt: string;
  openingSurplus: string;
  createdAt: string;
  updatedAt: string;
} & Record<(typeof PAYMENT_MONTH_FIELD_KEYS)[number], string> &
  Record<(typeof CALCULATED_CHARGE_FIELD_KEYS)[number], string>;

/** Input of the mock builders: any subset of the fields, amounts as DecimalLike. */
type PaymentOverrides = Partial<Omit<Payment, 'year'>> & {
  year?: number;
  [key: string]: unknown;
};

const zero = () => new Decimal(0);

export const createMockPayment = (
  overrides: PaymentOverrides = {}
): Payment => {
  const monthAmounts = Object.fromEntries(
    [...PAYMENT_MONTH_FIELD_KEYS, ...CALCULATED_CHARGE_FIELD_KEYS].map(
      (key) => [key, zero()]
    )
  );

  return {
    id: 'pay-1',
    apartmentId: 'apt-1',
    year: 2024,
    dateFrom: '2024-01-01T00:00:00.000Z',
    dateTo: '2024-12-31T00:00:00.000Z',
    openingBalance: zero(),
    calculatedClosingBalance: zero(),
    openingDebt: zero(),
    openingSurplus: zero(),
    createdAt: '2024-01-01T00:00:00.000Z',
    updatedAt: '2024-01-01T00:00:00.000Z',
    ...monthAmounts,
    ...overrides,
  } as Payment;
};
