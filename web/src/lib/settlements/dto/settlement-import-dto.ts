import type { SettlementDocumentType } from '@/lib/settlements/types/parsed-document';
import type {
  ConfirmationReason,
  SettlementRecordStatus,
} from '@/lib/settlements/types/prepared-file';
import type { SettlementIssue } from '@/lib/settlements/types/settlement-issue';

export interface SettlementConfirmation {
  key: string;
  reason: ConfirmationReason;
}

export interface SettlementPreviewRecordDto {
  key: string;
  apartmentExternalId: string | null;
  apartmentLabel: string;
  printedOwner: string;
  matchedOwner: string | null;
  periodFrom: string;
  periodTo: string;
  totalAmount: string;
  status: SettlementRecordStatus;
  confirmations: ConfirmationReason[];
}

export interface SettlementPreviewFileDto {
  fileName: string;
  documentType: SettlementDocumentType | null;
  errors: SettlementIssue[];
  warnings: SettlementIssue[];
  records: SettlementPreviewRecordDto[];
}

export interface SettlementPreviewResponse {
  files: SettlementPreviewFileDto[];
  /** Stored settlements that a clean import would remove; 0 otherwise */
  removals: number;
}

interface SettlementImportStats {
  created: number;
  updated: number;
  unchanged: number;
}

interface SettlementImportFileDto {
  fileName: string;
  imported: boolean;
  stats: SettlementImportStats;
  errors: SettlementIssue[];
  warnings: SettlementIssue[];
}

export interface SettlementImportResponse {
  success: boolean;
  files: SettlementImportFileDto[];
  /** Stored settlements that a clean import removed; 0 otherwise */
  removed: number;
}
