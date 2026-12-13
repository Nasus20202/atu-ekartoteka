import { describe, expect, it } from 'vitest';

import {
  getPeriodsBetween,
  monthIndexToPeriod,
} from '@/lib/shared/utils/period';

describe('monthIndexToPeriod', () => {
  it('converts a zero-based month index to YYYYMM', () => {
    expect(monthIndexToPeriod(2026, 0)).toBe('202601');
    expect(monthIndexToPeriod(2026, 11)).toBe('202612');
  });
});

describe('getPeriodsBetween', () => {
  it('lists every period inclusively across a year boundary', () => {
    expect(getPeriodsBetween('202511', '202602')).toEqual([
      '202511',
      '202512',
      '202601',
      '202602',
    ]);
  });

  it('returns a single period when start equals end', () => {
    expect(getPeriodsBetween('202605', '202605')).toEqual(['202605']);
  });

  it('returns nothing when start is after end', () => {
    expect(getPeriodsBetween('202606', '202605')).toEqual([]);
  });
});
