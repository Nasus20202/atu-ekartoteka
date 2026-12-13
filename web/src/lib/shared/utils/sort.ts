export type SortDirection = 'asc' | 'desc';

export const isSortDirection = (value: string): value is SortDirection =>
  value === 'asc' || value === 'desc';

export interface SortState<K extends string> {
  key: K;
  direction: SortDirection;
}

export type ApartmentSortKey = 'label' | 'owner' | 'share' | 'status';
export type UserSortKey = 'name' | 'email' | 'status' | 'apartments';
