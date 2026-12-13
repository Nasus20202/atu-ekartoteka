/** One homeowners association of the admin list, as the API sends it (ISO dates). */
export interface HoaListItemDto {
  id: string;
  externalId: string;
  name: string;
  apartmentCount: number;
  apartmentsDataDate: string | null;
  chargesDataDate: string | null;
  notificationsDataDate: string | null;
  createdAt: string;
  updatedAt: string;
}

/** `GET /api/admin/hoa` */
