/**
 * A payment as the SPA receives it: amounts are decimal strings, the twelve
 * monthly payments and charges are arrays, January first.
 */

import { Decimal } from 'decimal.js';

import type { DecimalLike } from '@/lib/shared/utils/decimal';
import type { components } from '@/platform/api/schema';

/** A payment as the browser receives it (`payments.Dto` in Go); dates are ISO strings. */
export type Payment = components['schemas']['Payments'];

const MONTHS_IN_YEAR = 12;

/** Input of the mock builders: any subset of the fields, amounts as DecimalLike. */
type PaymentOverrides = Partial<
  Omit<Payment, 'year' | 'monthPayments' | 'monthCharges'>
> & {
  year?: number;
  monthPayments?: readonly DecimalLike[];
  monthCharges?: readonly DecimalLike[];
};

/** Twelve monthly amounts as decimal strings; months not in `values` are zero. */
export const monthsOf = (
  values: Partial<Record<number, DecimalLike>> = {}
): string[] =>
  Array.from({ length: MONTHS_IN_YEAR }, (_, index) =>
    new Decimal(values[index] ?? 0).toString()
  );

export const createMockPayment = (overrides: PaymentOverrides = {}): Payment =>
  ({
    id: 'pay-1',
    apartmentId: 'apt-1',
    year: 2024,
    dateFrom: '2024-01-01T00:00:00.000Z',
    dateTo: '2024-12-31T00:00:00.000Z',
    openingBalance: '0',
    closingBalance: '0',
    openingDebt: '0',
    openingSurplus: '0',
    monthPayments: monthsOf(),
    monthCharges: monthsOf(),
    createdAt: '2024-01-01T00:00:00.000Z',
    updatedAt: '2024-01-01T00:00:00.000Z',
    ...overrides,
  }) as Payment;
