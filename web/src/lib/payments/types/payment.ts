import type {
  CALCULATED_CHARGE_FIELD_KEYS,
  PAYMENT_MONTH_FIELD_KEYS,
} from '@/lib/shared/utils/payment-months';

/**
 * A payment as the browser receives it (`payments.Dto` in Go): amounts are
 * decimal strings, the derived figures (monthly charges, closing balance)
 * replace the legacy fields, which are not part of the payload.
 */
export type Payment = {
  id: string;
  apartmentId: string;
  year: number;
  dateFrom: string;
  dateTo: string;
  openingBalance: string;
  calculatedClosingBalance: string;
  openingDebt: string;
  openingSurplus: string;
  createdAt: string;
  updatedAt: string;
} & Record<(typeof PAYMENT_MONTH_FIELD_KEYS)[number], string> &
  Record<(typeof CALCULATED_CHARGE_FIELD_KEYS)[number], string>;
