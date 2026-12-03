/** Reads the request's confirmations, keeping only positive whole numbers. */
export function parseConfirmedChargeRemovals(
  value: unknown
): Record<string, number> {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    return {};
  }

  return Object.fromEntries(
    Object.entries(value).filter(
      (entry): entry is [string, number] =>
        typeof entry[1] === 'number' &&
        Number.isInteger(entry[1]) &&
        entry[1] > 0
    )
  );
}
