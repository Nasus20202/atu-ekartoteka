import type { ApartmentSettlementsDto } from '@/lib/settlements/dto/settlement-view-dto';

/** One of the tenant's apartments, as needed to choose one and name it. */
interface ApartmentOption {
  id: string;
  address: string | null;
  building: string | null;
  number: string;
  owner: string | null;
  homeownersAssociation: { name: string };
}

/** `GET /api/settlements/apartments/{id}` */
export interface TenantSettlementsResponse {
  apartments: ApartmentOption[];
  apartment: ApartmentOption;
  data: ApartmentSettlementsDto;
}

/** `GET /api/settlements/default-apartment` */
export interface DefaultApartmentResponse {
  apartmentId: string | null;
}
