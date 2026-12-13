import { Decimal } from 'decimal.js';
import { describe, expect, it } from 'vitest';

import { toDecimal } from '@/lib/shared/utils/decimal';

describe('decimal helpers', () => {
  it('normalizes numbers', () => {
    expect(toDecimal(12.34).toFixed(2)).toBe('12.34');
  });

  it('normalizes strings', () => {
    expect(toDecimal('12.3400').toFixed(4)).toBe('12.3400');
  });

  it('returns existing decimals unchanged', () => {
    const decimal = new Decimal('12.3400');

    expect(toDecimal(decimal)).toBe(decimal);
  });

  it('round-trips 4 fractional digits', () => {
    expect(toDecimal('100.0725').toFixed(4)).toBe('100.0725');
  });
});
