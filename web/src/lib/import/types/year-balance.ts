import type { components } from '@/platform/api/schema';

type YearStatus = NonNullable<
  components['schemas']['YearBalanceRow']['status']
>;

export interface YearRecord {
  apartmentLabel: string;
  ownerId: string;
  opening: string;
  closing: string;
  nextOpening: string | null;
  difference: string | null;
  status: NonNullable<components['schemas']['YearRecord']['status']>;
  isNew: boolean;
}

export interface YearBalanceRow {
  year: number;
  openingBalance: string;
  calculatedClosing: string;
  closingMismatch: boolean;
  issueCount: number;
  status: YearStatus;
  records: YearRecord[];
  newRecordsOpening: string;
}
