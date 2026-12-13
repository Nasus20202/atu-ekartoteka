import type { ImportResult } from '@/components/import/types';

/** Held back results first, so a question is not lost below finished imports. */
export function pendingFirst(results: ImportResult[]): ImportResult[] {
  return [...results].sort(
    (a, b) =>
      Number(Boolean(b.pendingChargeRemoval)) -
      Number(Boolean(a.pendingChargeRemoval))
  );
}

/** The removals the admin saw, by HOA: what a confirmation has to cover. */
export function pendingRemovals(results: ImportResult[]) {
  const removals: Record<string, number> = {};
  for (const { hoaId, pendingChargeRemoval } of results) {
    if (pendingChargeRemoval) removals[hoaId] = pendingChargeRemoval.removed;
  }
  return removals;
}
