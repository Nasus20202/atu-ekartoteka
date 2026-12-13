import type { Apartment } from '@/lib/apartments/types/apartment';
import type { ChargeNotification } from '@/lib/charges/types/charge';
import type { Payment } from '@/lib/payments/types/payment';

/** `GET /api/dashboard/context` */
export interface DashboardContext {
  userId: string;
  startYear: number;
  currentPeriod: string;
  previousPeriod: string;
  cutoffPeriod: string;
}

export interface DashboardApartment extends Apartment {
  chargeNotifications: ChargeNotification[];
  payments: Payment[];
}

/** `GET /api/dashboard/user` */
export interface DashboardUser {
  id: string;
  name: string | null;
  email?: string;
  apartments: DashboardApartment[];
}

export interface PeriodChargeTotal {
  period: string;
  count: number;
  total: string;
}

/** `GET /api/dashboard/charge-totals` */
export interface ChargeTotals {
  current: PeriodChargeTotal;
  previous: PeriodChargeTotal;
}

interface MonthlyCharge {
  period: string;
  totalAmount: string;
}

interface ApartmentMonthlyCharges {
  apartmentId: string;
  charges: MonthlyCharge[];
}

/** `GET /api/dashboard/monthly-charges` */
export type MonthlyCharges = ApartmentMonthlyCharges[];
