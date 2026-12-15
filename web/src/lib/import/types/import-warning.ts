import type { components } from '@/platform/api/schema';

export type ImportWarningKind = NonNullable<
  components['schemas']['ImportWarning']['kind']
>;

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
