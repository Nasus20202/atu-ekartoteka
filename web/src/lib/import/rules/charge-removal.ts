import type { ChargeRemoval } from '@/lib/import/types/import-result';

/** The part of the charges the file covers that the import would delete. */
export function chargeRemovalShare({ removed, kept }: ChargeRemoval): number {
  const total = removed + kept;
  return total === 0 ? 0 : removed / total;
}
