import type { Payment } from '@/lib/payments/types/payment';
import { toIsoString } from '@/lib/shared/iso-string';
import { type DecimalLike, toDecimal } from '@/lib/shared/utils/decimal';

export const PAYMENT_AMOUNT_ARRAY_KEYS = [
  'monthPayments',
  'monthCharges',
] as const;
export const PAYMENT_AMOUNT_FIELD_KEYS = [
  'openingBalance',
  'closingBalance',
  'openingDebt',
  'openingSurplus',
] as const;

type PaymentAmountArrayKey = (typeof PAYMENT_AMOUNT_ARRAY_KEYS)[number];
type PaymentAmountFieldKey = (typeof PAYMENT_AMOUNT_FIELD_KEYS)[number];
type PaymentDateFieldKey = 'dateFrom' | 'dateTo' | 'createdAt' | 'updatedAt';
type PaymentBaseFields = Omit<
  Payment,
  PaymentAmountFieldKey | PaymentAmountArrayKey | PaymentDateFieldKey
>;

export type PaymentDtoSource = PaymentBaseFields &
  Record<PaymentAmountFieldKey, DecimalLike> &
  Record<PaymentAmountArrayKey, readonly DecimalLike[]> &
  Record<PaymentDateFieldKey, Date | string>;

export type PaymentPdfDto = PaymentBaseFields &
  Record<PaymentAmountFieldKey, string> &
  Record<PaymentAmountArrayKey, string[]> &
  Record<PaymentDateFieldKey, string>;

export type PaymentListItemDto = PaymentPdfDto;

export function toPaymentPdfDto(payment: PaymentDtoSource): PaymentPdfDto {
  const dto = {
    ...payment,
    dateFrom: toIsoString(payment.dateFrom),
    dateTo: toIsoString(payment.dateTo),
    createdAt: toIsoString(payment.createdAt),
    updatedAt: toIsoString(payment.updatedAt),
  } as PaymentPdfDto;

  for (const key of PAYMENT_AMOUNT_FIELD_KEYS) {
    dto[key] = toDecimal(payment[key]).toString();
  }
  for (const key of PAYMENT_AMOUNT_ARRAY_KEYS) {
    dto[key] = payment[key].map((value) => toDecimal(value).toString());
  }

  return dto;
}

export function toPaymentListItemDto(payment: PaymentDtoSource): PaymentPdfDto {
  return toPaymentPdfDto(payment);
}
