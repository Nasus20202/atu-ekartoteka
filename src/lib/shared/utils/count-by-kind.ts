/** Counts items per `kind`, for log lines that must not carry the items themselves. */
export function countByKind(
  items: readonly { kind: string }[]
): Record<string, number> {
  const counts: Record<string, number> = {};
  for (const { kind } of items) {
    counts[kind] = (counts[kind] ?? 0) + 1;
  }
  return counts;
}
