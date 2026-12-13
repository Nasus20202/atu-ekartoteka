import { type SortState } from '@/lib/shared/utils/sort';

export type ReadingSortKey =
  | 'device'
  | 'serialNumber'
  | 'startDate'
  | 'startValue'
  | 'endDate'
  | 'endValue'
  | 'consumption';

/** How the table of readings is narrowed and ordered. */
export interface ReadingsQuery {
  /** Device of the only meter to list, or null for every meter */
  meter: string | null;
  sort: SortState<ReadingSortKey>;
}
