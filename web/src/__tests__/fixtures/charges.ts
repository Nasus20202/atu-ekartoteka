/** A charge or a notification line as the SPA receives it; amounts are strings. */

import { Decimal } from 'decimal.js';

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

type ChargeOverrides = Partial<Omit<Charge, 'externalLineNo'>> & {
  externalLineNo?: number;
  [key: string]: unknown;
};

type NotificationOverrides = Partial<Omit<ChargeNotification, 'lineNo'>> & {
  lineNo?: number;
  [key: string]: unknown;
};

export const createMockCharge = (overrides: ChargeOverrides = {}): Charge =>
  ({
    id: 'charge-1',
    externalLineNo: 1,
    apartmentId: 'apt-1',
    dateFrom: '2025-01-01T00:00:00.000Z',
    dateTo: '2025-01-31T00:00:00.000Z',
    period: '202501',
    description: 'Fundusz remontowy',
    quantity: new Decimal(1).toString(),
    unit: 'm2',
    unitPrice: new Decimal('10.5').toString(),
    totalAmount: new Decimal('10.5').toString(),
    createdAt: '2025-01-01T00:00:00.000Z',
    updatedAt: '2025-01-01T00:00:00.000Z',
    ...overrides,
  }) as Charge;

export const createMockChargeNotification = (
  overrides: NotificationOverrides = {}
): ChargeNotification =>
  ({
    id: 'notification-1',
    lineNo: 1,
    apartmentId: 'apt-1',
    description: 'Woda',
    quantity: new Decimal(2).toString(),
    unit: 'm3',
    unitPrice: new Decimal('12.5').toString(),
    totalAmount: new Decimal(25).toString(),
    createdAt: '2025-01-01T00:00:00.000Z',
    updatedAt: '2025-01-01T00:00:00.000Z',
    ...overrides,
  }) as ChargeNotification;
