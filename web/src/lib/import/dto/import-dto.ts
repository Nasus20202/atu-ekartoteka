import type {
  ImportError,
  ImportErrorItem,
} from '@/lib/import/types/import-error';
import type {
  ChargeRemoval,
  EntityStats,
} from '@/lib/import/types/import-result';
import type { ImportWarning } from '@/lib/import/types/import-warning';
import type { YearBalanceRow } from '@/lib/import/types/year-balance';

/** The outcome of importing (or validating) one HOA. Dates are ISO strings. */
export interface ImportResultDto {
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

/** The response of `POST /api/admin/import` and `POST /api/admin/import/validate`. */
export interface ImportResponseDto {
  success: boolean;
  results: ImportResultDto[];
  errors: ImportError[];
  fullValidationSkipped?: boolean;
}
