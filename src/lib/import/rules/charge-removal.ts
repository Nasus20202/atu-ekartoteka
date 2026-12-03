import {
  CHARGE_REMOVAL_MAX_SHARE,
  CHARGE_REMOVAL_MIN_COUNT,
} from '@/lib/import/rules/constants';
import type { ChargeRemoval } from '@/lib/import/types/import-result';

/** The part of the charges the file covers that the import would delete. */
export function chargeRemovalShare({ removed, kept }: ChargeRemoval): number {
  const total = removed + kept;
  return total === 0 ? 0 : removed / total;
}

/**
 * A large removal needs the admin's confirmation. A confirmation covers at
 * most the number of charges the admin saw.
 */
export function needsChargeRemovalConfirmation(
  removal: ChargeRemoval,
  confirmed = 0
): boolean {
  return (
    removal.removed >= CHARGE_REMOVAL_MIN_COUNT &&
    chargeRemovalShare(removal) > CHARGE_REMOVAL_MAX_SHARE &&
    removal.removed > confirmed
  );
}
