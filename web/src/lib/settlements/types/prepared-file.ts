export interface SettlementImportOptions {
  /** First removes the stored settlements of the same kind and periods */
  cleanImport: boolean;
  /** Reports the findings of the checks as warnings */
  skipValidation: boolean;
}

/** A file that has been read and matched, before the checks against data. */
export type SettlementRecordStatus =
  'new' | 'changed' | 'unchanged' | 'blocked';

export type ConfirmationReason = 'owner-annotation' | 'replace';
