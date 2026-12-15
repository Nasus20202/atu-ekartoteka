import type { components } from '@/platform/api/schema';

export type SettlementIssueKind = NonNullable<
  components['schemas']['Issue']['kind']
>;

type SettlementIssueSeverity = NonNullable<
  components['schemas']['Issue']['severity']
>;

export interface SettlementIssue {
  kind: SettlementIssueKind;
  severity: SettlementIssueSeverity;
  fileName: string;
  page?: number;
  apartmentExternalId?: string;
  message: string;
}
