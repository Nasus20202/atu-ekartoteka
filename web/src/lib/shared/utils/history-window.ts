/** The first calendar year a tenant sees, `yearsBack` full years back. */
export function getHistoryStartYear(now: Date, yearsBack: number): number {
  return now.getFullYear() - yearsBack;
}
