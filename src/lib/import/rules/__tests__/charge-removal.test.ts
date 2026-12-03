import { describe, expect, it } from 'vitest';

import {
  chargeRemovalShare,
  needsChargeRemovalConfirmation,
} from '@/lib/import/rules/charge-removal';
import {
  CHARGE_REMOVAL_MAX_SHARE,
  CHARGE_REMOVAL_MIN_COUNT,
} from '@/lib/import/rules/constants';

const MIN = CHARGE_REMOVAL_MIN_COUNT;
// The kept count at which `removed` charges are exactly the maximum share
const keptAtMaxShare = (removed: number) =>
  Math.round(
    (removed * (1 - CHARGE_REMOVAL_MAX_SHARE)) / CHARGE_REMOVAL_MAX_SHARE
  );

describe('chargeRemovalShare', () => {
  it('is the removed part of everything the file covers', () => {
    expect(chargeRemovalShare({ removed: 1, kept: 3 })).toBe(0.25);
  });

  it('is zero when nothing is stored', () => {
    expect(chargeRemovalShare({ removed: 0, kept: 0 })).toBe(0);
  });
});

describe('needsChargeRemovalConfirmation', () => {
  it('needs none when nothing is removed', () => {
    expect(needsChargeRemovalConfirmation({ removed: 0, kept: 50 })).toBe(
      false
    );
  });

  it('needs none below the minimum count, even when it is every charge', () => {
    expect(needsChargeRemovalConfirmation({ removed: MIN - 1, kept: 0 })).toBe(
      false
    );
  });

  it('needs one at the minimum count above the maximum share', () => {
    expect(needsChargeRemovalConfirmation({ removed: MIN, kept: 0 })).toBe(
      true
    );
  });

  it('needs none at exactly the maximum share', () => {
    expect(
      needsChargeRemovalConfirmation({
        removed: MIN,
        kept: keptAtMaxShare(MIN),
      })
    ).toBe(false);
  });

  it('needs one just above the maximum share', () => {
    expect(
      needsChargeRemovalConfirmation({
        removed: MIN,
        kept: keptAtMaxShare(MIN) - 1,
      })
    ).toBe(true);
  });

  it('needs none for a large removal that is a small share', () => {
    expect(needsChargeRemovalConfirmation({ removed: 100, kept: 10_000 })).toBe(
      false
    );
  });

  it('accepts a confirmation that covers the removal', () => {
    const removal = { removed: MIN + 5, kept: 0 };

    expect(needsChargeRemovalConfirmation(removal, MIN + 5)).toBe(false);
    expect(needsChargeRemovalConfirmation(removal, MIN + 9)).toBe(false);
  });

  it('asks again when the removal grew past the confirmation', () => {
    expect(
      needsChargeRemovalConfirmation({ removed: MIN + 6, kept: 0 }, MIN + 5)
    ).toBe(true);
  });
});
