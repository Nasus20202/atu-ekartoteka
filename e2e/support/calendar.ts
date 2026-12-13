// Copy of the date helpers of src/lib/shared/utils/calendar.ts that the specs
// use to name a day the way the date picker labels it

const DAY_FORMAT = new Intl.DateTimeFormat('pl-PL', {
  day: 'numeric',
  month: 'long',
  year: 'numeric',
});

/** A local date from "YYYY-MM-DD". */
export function parseIsoDate(iso: string): Date {
  const [year, month, day] = iso.split('-').map(Number);
  return new Date(year, month - 1, day);
}

/** "27 listopada 2026" */
export const formatLongDay = (iso: string) =>
  DAY_FORMAT.format(parseIsoDate(iso));
