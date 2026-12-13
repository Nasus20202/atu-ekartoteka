import type { Apartment } from '@/lib/apartments/types/apartment';
import type { Payment } from '@/lib/payments/types/payment';
import { parsePaymentYear } from '@/pages/dashboard/payments/[apartmentId]/[year]/payment-summary';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { useParams } from '@/platform/router/hooks';

/** `GET /api/payments/apartments/{id}/{year}` */
interface PaymentDetails {
  apartment: Apartment;
  payment: Payment;
  paymentYears: number[];
  cutoffPeriod: string;
}

/**
 * The payment detail of the address on screen, shared by every section of
 * the page (one query read). An unreadable year or a 404 shows the not-found
 * view.
 */
export function usePaymentDetails() {
  const { apartmentId, year } = useParams<{
    apartmentId: string;
    year: string;
  }>();
  const yearNumber = parsePaymentYear(year ?? '');

  if (yearNumber === null) {
    throwNotFound();
  }

  const { data, error, isLoading } = useApiData<PaymentDetails>(
    `/api/payments/apartments/${apartmentId}/${yearNumber}`
  );

  if (error && isApiNotFoundError(error)) {
    throwNotFound();
  }
  if (error && !isApiForbidden(error)) {
    throw error;
  }

  return { data, error, isLoading } as const;
}
