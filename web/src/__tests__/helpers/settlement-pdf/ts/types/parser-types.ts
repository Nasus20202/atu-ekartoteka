// Parser-chain types copied from lib/settlements/types for test support:
// the production files keep their own definitions unexported (used by the
// settlement import components), these copies serve the relocated TS
// parser used only by fixture helpers.

import type { UtilitySettlementLineKind } from '@/__tests__/helpers/settlement-pdf/ts/rules/constants';
import type { SettlementDocumentType } from '@/lib/settlements/types/parsed-document';
import type {
  ConfirmationReason,
  SettlementRecordStatus,
} from '@/lib/settlements/types/prepared-file';
import type { SettlementIssue } from '@/lib/settlements/types/settlement-issue';
import type { Decimal } from '@/lib/shared/utils/decimal';

export interface AnnualItem {
  page: number;
  title: string;
  basisDescription: string;
  periodFrom: string;
  periodTo: string;
  communityAmount: Decimal;
  flatBasis: Decimal;
  communityBasis: Decimal;
  coefficient: Decimal;
  amount: Decimal;
}

export interface ApartmentAddress {
  street: string;
  building: string;
  number: string;
}

export interface ParseProblem {
  kind: 'unreadable' | 'unknown-document' | 'unrecognised';
  page?: number;
  message: string;
}

export interface UtilityDocument {
  type: 'utility';
  records: ParsedUtilityRecord[];
  problems: ParseProblem[];
}

export interface AnnualDocument {
  type: 'annual';
  records: ParsedAnnualRecord[];
  ownerTotals: AnnualOwnerTotal[];
  problems: ParseProblem[];
}

export type ParsedDocument = UtilityDocument | AnnualDocument | UnknownDocument;

export interface SettlementUpload {
  fileName: string;
  data: Uint8Array;
}

export interface CheckedFile extends Omit<PreparedFile, 'records'> {
  records: CheckedRecord[];
}

export type SettlementIssueSeverity = 'error' | 'warning';

export interface ChargeRow {
  period: string;
  description: string;
  quantity: Decimal;
  unitPrice: Decimal;
  totalAmount: Decimal;
}

export interface ReplacedPeriods {
  type: SettlementDocumentType;
  homeownersAssociationId: string;
  periods: StoredPeriod[];
}

export interface MeterRow {
  device: string;
  serialNumber: string;
  label: string;
  unit: string;
  startDate: string;
  startValue: Decimal;
  endDate: string;
  endValue: Decimal;
  consumption: Decimal;
}

interface UnknownDocument {
  type: null;
  records: [];
  problems: ParseProblem[];
}

interface PreparedFile {
  fileName: string;
  documentType: SettlementDocumentType | null;
  records: MatchedRecord[];
  issues: SettlementIssue[];
}

type CheckedRecord = MatchedRecord & {
  key: string;
  status: SettlementRecordStatus;
  confirmations: ConfirmationReason[];
};

type SettlementRecord =
  | { type: 'utility'; record: ParsedUtilityRecord }
  | { type: 'annual'; record: ParsedAnnualRecord };

type MatchedRecord = SettlementRecord & {
  apartmentLabel: string;
  apartment: ApartmentCandidate | null;
  annotated: boolean;
  issues: SettlementIssue[];
};

interface StoredPeriod {
  periodFrom: string;
  periodTo: string;
}

export interface ParsedAnnualRecord {
  address: ApartmentAddress;
  /** The apartment as printed, e.g. "Lipowa 5 / 2" */
  apartmentLabel: string;
  printedOwner: string;
  periodFrom: string;
  periodTo: string;
  issuedOn: string;
  totalAmount: Decimal;
  items: AnnualItem[];
  apartmentTotals: AnnualApartmentTotal[];
}

export interface AnnualOwnerTotal {
  page: number;
  printedOwner: string;
  total: Decimal;
  apartmentSum: Decimal;
}

export interface ParsedUtilityRecord {
  apartmentExternalId: string;
  printedOwner: string;
  periodFrom: string;
  periodTo: string;
  issuedOn: string;
  totalAmount: Decimal;
  lines: UtilityLine[];
  summaries: UtilitySummaryRow[];
  readings: MeterRow[];
  pageTotals: UtilityPageTotal[];
}

export interface ApartmentCandidate {
  id: string;
  externalApartmentId: string;
  homeownersAssociationId: string;
  owner: string | null;
  address: string | null;
  building: string | null;
  number: string;
  validFrom: Date | null;
  validTo: Date | null;
}

interface AnnualApartmentTotal {
  page: number;
  total: Decimal;
  itemSum: Decimal;
}

interface UtilityLine {
  kind: UtilitySettlementLineKind;
  description: string;
  dateFrom: string;
  dateTo: string;
  quantity: Decimal;
  unitPrice: Decimal;
  amount: Decimal;
}

interface UtilitySummaryRow {
  code: string;
  consumption: Decimal;
  advanceQuantity: Decimal;
  difference: Decimal;
  amount: Decimal;
}

interface UtilityPageTotal {
  page: number;
  total: Decimal;
  summarySum: Decimal;
}
