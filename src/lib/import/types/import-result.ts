import type {
  ImportError,
  ImportErrorItem,
} from '@/lib/import/types/import-error';
import type { ImportWarning } from '@/lib/import/types/import-warning';
import type { YearBalanceRow } from '@/lib/import/types/year-balance';

export interface EntityStats {
  created: number;
  updated: number;
  skipped: number;
  deleted: number;
  total: number;
}

/** Charges an import would delete from one HOA, and the ones the file keeps. */
export interface ChargeRemoval {
  removed: number;
  kept: number;
}

export interface HOAImportResult {
  hoaId: string;
  hoaName?: string;
  apartments: EntityStats;
  charges?: EntityStats;
  notifications?: EntityStats;
  payments?: EntityStats;
  errors: ImportErrorItem[];
  warnings: ImportWarning[];
  // The removal the import was held back for until the admin confirms it
  pendingChargeRemoval?: ChargeRemoval;
  // Data-as-of dates from WMB files
  apartmentsDataDate?: Date;
  chargesDataDate?: Date;
  notificationsDataDate?: Date;
  yearBalances?: YearBalanceRow[];
}

export interface BatchImportResult {
  success: boolean;
  results: HOAImportResult[];
  errors: ImportError[];
}
