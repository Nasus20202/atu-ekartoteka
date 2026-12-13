// Copy of the response types in src/lib/settlements/dto/settlement-import-dto.ts and src/lib/settlements/types/.
// The visual specs type the bodies they fake with them.

export type SettlementDocumentType = 'utility' | 'annual';

export type SettlementRecordStatus =
  'new' | 'changed' | 'unchanged' | 'blocked';

export type ConfirmationReason = 'owner-annotation' | 'replace';

export type SettlementIssueKind =
  | 'unreadable'
  | 'unknown-document'
  | 'unrecognised'
  | 'duplicate'
  | 'match'
  | 'inconsistent'
  | 'unstorable'
  | 'aborted'
  | 'rounding'
  | 'meter-billed'
  | 'ungrouped'
  | 'charges'
  | 'not-verified'
  | 'community'
  | 'overlap'
  | 'continuity'
  | 'serial'
  | 'owner-period'
  | 'confirmation'
  | 'database';

export type SettlementIssueSeverity = 'error' | 'warning';

export interface SettlementIssue {
  kind: SettlementIssueKind;
  severity: SettlementIssueSeverity;
  fileName: string;
  page?: number;
  apartmentExternalId?: string;
  message: string;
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
