import { describe, expect, it } from 'vitest';

import { parseConfirmedChargeRemovals } from '@/lib/import/validation/confirmed-removals';

describe('parseConfirmedChargeRemovals', () => {
  it('keeps positive whole numbers', () => {
    expect(parseConfirmedChargeRemovals({ A: 55, B: 1 })).toEqual({
      A: 55,
      B: 1,
    });
  });

  it.each([
    ['zero', { A: 0 }],
    ['negative', { A: -3 }],
    ['fractional', { A: 1.5 }],
    ['text', { A: '55' }],
    ['null', { A: null }],
  ])('drops a %s value', (_, value) => {
    expect(parseConfirmedChargeRemovals(value)).toEqual({});
  });

  it.each([
    ['a string', '55'],
    ['an array', [55]],
    ['null', null],
    ['nothing', undefined],
  ])('ignores %s', (_, value) => {
    expect(parseConfirmedChargeRemovals(value)).toEqual({});
  });
});
