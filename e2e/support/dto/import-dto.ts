// Copy of the response types in src/components/import/types.ts and src/lib/import/types/.
// The visual specs type the bodies they fake with them.

export type ImportErrorKind =
  | 'duplicate-records'
  | 'balance-mismatch'
  | 'database'
  | 'transaction'
  | 'charge-removal-unconfirmed'
  | 'missing-files'
  | 'file-error';

export interface ImportErrorItem {
  kind: ImportErrorKind;
  message: string;
  // Year the error belongs to; undefined when it applies to the whole HOA
  year?: number;
}

// Error about a whole batch: a file that could not be read or an HOA that could not be imported
export interface ImportError extends ImportErrorItem {
  hoaId?: string;
  file?: string;
}

export type ImportWarningKind =
  | 'line-total'
  | 'charges-mismatch'
  | 'opening-balance-file'
  | 'opening-balance-calculated'
  | 'charges-removed'
  | 'skipped-records';

export interface ImportWarning {
  kind: ImportWarningKind;
  apartmentExternalId: string;
  period?: string;
  year?: number;
  lineNo?: number;
  difference?: string;
  // Charges mismatch only: differing months and how many of them the settlement lines explain
  months?: { differing: number; explainedBySettlement: number };
  message: string;
}

export type YearStatus = 'ok' | 'warning' | 'error';

export interface YearRecord {
  apartmentLabel: string;
  ownerId: string;
  opening: string;
  closing: string;
  nextOpening: string | null;
  difference: string | null;
  status: 'match' | 'mismatch' | 'ended' | 'last';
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

export interface ChargeRemoval {
  removed: number;
  kept: number;
}

export interface EntityStats {
  created: number;
  updated: number;
  skipped: number;
  deleted: number;
  total: number;
}

export interface ImportResult {
  hoaId: string;
  hoaName?: string;
  apartments: EntityStats;
  errors: ImportErrorItem[];
  warnings: ImportWarning[];
  pendingChargeRemoval?: ChargeRemoval;
  charges?: EntityStats;
  notifications?: EntityStats;
  payments?: EntityStats;
  apartmentsDataDate?: string;
  chargesDataDate?: string;
  notificationsDataDate?: string;
  yearBalances?: YearBalanceRow[];
}

export interface ImportResponse {
  success: boolean;
  results: ImportResult[];
  errors: ImportError[];
  fullValidationSkipped?: boolean;
}
