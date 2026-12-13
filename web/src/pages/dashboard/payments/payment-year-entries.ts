import type { Apartment } from '@/lib/apartments/types/apartment';
import { toPaymentListItemDto } from '@/lib/payments/dto/payment-dto';
import type { Payment } from '@/lib/payments/types/payment';
import { formatDate } from '@/lib/shared/utils';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';

export interface ApartmentWithPayments extends Apartment {
  payments: Payment[];
}

export function toPaymentYearEntries(apartment: ApartmentWithPayments) {
  const apartmentLabel = formatApartmentLabel(apartment);

  return apartment.payments.map((payment) => ({
    payment: toPaymentListItemDto(payment),
    apartmentId: apartment.id,
    apartmentLabel,
    hoaName: apartment.homeownersAssociation?.name ?? '',
    dateFromLabel: formatDate(new Date(payment.dateFrom)),
    dateToLabel: formatDate(new Date(payment.dateTo)),
  }));
}
