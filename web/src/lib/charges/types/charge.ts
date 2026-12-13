import type { DecimalLike } from '@/lib/shared/utils/decimal';

/** A charge line as the browser receives it (`charges.DisplayDto` in Go). */
export interface Charge {
  id: string;
  externalLineNo: number;
  apartmentId: string;
  dateFrom: string;
  dateTo: string;
  period: string;
  description: string;
  quantity: string;
  unit: string;
  unitPrice: string;
  totalAmount: string;
  createdAt: string;
  updatedAt: string;
}

/** A notification line as the browser receives it (`apartments.NotificationDto` in Go). */
export interface ChargeNotification {
  id: string;
  lineNo: number;
  apartmentId: string;
  description: string;
  quantity: string;
  unit: string;
  unitPrice: string;
  totalAmount: string;
  createdAt: string;
  updatedAt: string;
}

export type ChargeDisplay = {
  id: string;
  description: string;
  quantity: DecimalLike;
  unit: string;
  unitPrice: DecimalLike;
  totalAmount: DecimalLike;
  dateFrom: Date;
  dateTo: Date;
};
