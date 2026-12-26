import type { MeterReadingDto } from '@/lib/settlements/dto/settlement-view-dto';
import { toDecimal } from '@/lib/shared/utils/decimal';
import { isSortDirection, type SortState } from '@/lib/shared/utils/sort';

type ReadingSortKey =
  | 'device'
  | 'serialNumber'
  | 'startDate'
  | 'startValue'
  | 'endDate'
  | 'endValue'
  | 'consumption';

/** The columns the readings table can be ordered by. */
const READING_SORT_KEYS: readonly ReadingSortKey[] = [
  'device',
  'serialNumber',
  'startDate',
  'startValue',
  'endDate',
  'endValue',
  'consumption',
];

/** How the table of readings is narrowed and ordered. */
export interface ReadingsQuery {
  /** Device of the only meter to list, or null for every meter */
  meter: string | null;
  sort: SortState<ReadingSortKey>;
}

/** The default order lists the newest readings first. */
const DEFAULT_READING_SORT: SortState<ReadingSortKey> = {
  key: 'endDate',
  direction: 'desc',
};

const isReadingSortKey = (value: string): value is ReadingSortKey =>
  (READING_SORT_KEYS as readonly string[]).includes(value);

/**
 * Reads the table state of the address; anything unknown falls back to the
 * default order, as the server did when it ordered the readings. The meter
 * applies on its own.
 */
export function toReadingsQuery(
  meter: string | null,
  key: string | null,
  direction: string | null
): ReadingsQuery {
  const sort: SortState<ReadingSortKey> =
    key !== null &&
    direction !== null &&
    isSortDirection(direction) &&
    isReadingSortKey(key)
      ? { key, direction }
      : DEFAULT_READING_SORT;
  return { meter, sort };
}

// Numeric-aware Polish order: "CW 2" before "CW 10", as the database collation
const collator = new Intl.Collator('pl', { numeric: true });

const compareText = (a: string, b: string): number => collator.compare(a, b);

/** ISO calendar days order chronologically as text. */
const compareDay = (a: string, b: string): number =>
  a < b ? -1 : a > b ? 1 : 0;

const compareValue = (a: string, b: string): number =>
  toDecimal(a).cmp(toDecimal(b));

const COMPARATORS: Record<
  ReadingSortKey,
  (a: MeterReadingDto, b: MeterReadingDto) => number
> = {
  device: (a, b) => compareText(a.device, b.device),
  serialNumber: (a, b) => compareText(a.serialNumber, b.serialNumber),
  startDate: (a, b) => compareDay(a.startDate, b.startDate),
  startValue: (a, b) => compareValue(a.startValue, b.startValue),
  endDate: (a, b) => compareDay(a.endDate, b.endDate),
  endValue: (a, b) => compareValue(a.endValue, b.endValue),
  consumption: (a, b) => compareValue(a.consumption, b.consumption),
};

/**
 * The readings of the table: narrowed to the chosen meter and ordered in the
 * browser, where the whole list already is. Ties fall to the newest reading,
 * then the device and the id, as the default order does.
 */
export function selectReadings(
  readings: MeterReadingDto[],
  query: ReadingsQuery
): MeterReadingDto[] {
  const narrowed = query.meter
    ? readings.filter((reading) => reading.device === query.meter)
    : readings;
  const primary = COMPARATORS[query.sort.key];
  const sign = query.sort.direction === 'desc' ? -1 : 1;

  return [...narrowed].sort(
    (a, b) =>
      sign * primary(a, b) ||
      compareDay(b.endDate, a.endDate) ||
      compareText(a.device, b.device) ||
      compareText(a.id, b.id)
  );
}
