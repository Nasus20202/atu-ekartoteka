export interface SettlementImportOptions {
  /** First removes the stored settlements of the same kind and periods */
  cleanImport: boolean;
  /** Reports the findings of the checks as warnings */
  skipValidation: boolean;
}

import type { components } from '@/platform/api/schema';

/** A file that has been read and matched, before the checks against data. */
export type SettlementRecordStatus = NonNullable<
  components['schemas']['PreviewRecord']['status']
>;

export type ConfirmationReason = NonNullable<
  components['schemas']['Confirmation']['reason']
>;
