import { describe, expect, it } from 'vitest';

import { createMockPayment, monthsOf } from '@/__tests__/fixtures';
import {
  getPaymentSummary,
  parsePaymentYear,
} from '@/pages/dashboard/payments/[apartmentId]/[year]/payment-summary';

describe('parsePaymentYear', () => {
  it('parses a year within the supported range', () => {
    expect(parsePaymentYear('2025')).toBe(2025);
    expect(parsePaymentYear('1900')).toBe(1900);
    expect(parsePaymentYear('2100')).toBe(2100);
  });

  it.each(['abc', '1899', '2101'])('rejects %s', (year) => {
    expect(parsePaymentYear(year)).toBeNull();
  });
});

describe('getPaymentSummary', () => {
  it('sums monthly payments and charges and keeps the balances', () => {
    const summary = getPaymentSummary(
      createMockPayment({
        monthPayments: monthsOf({ 0: '100.5', 11: '20' }),
        monthCharges: monthsOf({ 2: '42.0725' }),
        openingBalance: '-5',
        closingBalance: '73',
      })
    );

    expect(summary.totalPayments.toString()).toBe('120.5');
    expect(summary.totalCharges.toString()).toBe('42.0725');
    expect(summary.openingBalance.toString()).toBe('-5');
    expect(summary.closingBalance.toString()).toBe('73');
  });
});
