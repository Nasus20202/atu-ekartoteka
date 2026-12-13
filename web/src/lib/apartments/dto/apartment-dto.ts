import type { ChargePeriodItemDto } from '@/lib/charges/dto/charge-dto';
import type { PaymentPdfDto } from '@/lib/payments/dto/payment-dto';

/** An apartment as the server sends it inside a user (`apartments.SummaryDto`). */
export interface ApartmentSummaryDto {
  id: string;
  externalOwnerId: string;
  externalApartmentId: string;
  owner: string | null;
  email: string | null;
  address: string | null;
  building: string | null;
  number: string;
  postalCode: string | null;
  city: string | null;
  shareRatio: number | null;
  isActive: boolean;
}

interface HomeownersAssociationSummaryDto {
  id: string;
  externalId: string;
  name: string;
}

export interface HomeownersAssociationNoticeDto extends HomeownersAssociationSummaryDto {
  header: string | null;
  footer: string | null;
}

export interface ApartmentAssignedUserDto {
  id: string;
  name: string | null;
  email: string;
}

export interface ChargeNotificationDto {
  id: string;
  lineNo: number;
  description: string;
  quantity: string;
  unit: string;
  unitPrice: string;
  totalAmount: string;
  createdAt: string;
  updatedAt: string;
}

/** The admin apartment detail: `GET /api/admin/apartments/{apartmentId}`. */
export interface ApartmentDetailDto extends ApartmentSummaryDto {
  homeownersAssociation: HomeownersAssociationSummaryDto;
  user: ApartmentAssignedUserDto | null;
  charges: ChargePeriodItemDto[];
  chargeNotifications: ChargeNotificationDto[];
  payments: PaymentPdfDto[];
  validFrom: string | null;
  validTo: string | null;
}

/** `GET /api/admin/apartments` */
export interface HoaApartmentsResponse {
  apartments: ApartmentSummaryDto[];
  hoa: HomeownersAssociationNoticeDto | null;
  pagination: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;
  };
}
