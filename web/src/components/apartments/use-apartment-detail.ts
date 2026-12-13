import { settlementSelectionQuery } from '@/components/settlements/settlement-search-params';
import type { ApartmentDetailDto } from '@/lib/apartments/dto/apartment-dto';
import type { ApartmentSettlementsDto } from '@/lib/settlements/dto/settlement-view-dto';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { useParams, useSearchParams } from '@/platform/router/hooks';

/** The admin apartment detail with its settlements in one read. */
interface ApartmentDetailResponse extends ApartmentDetailDto {
  settlements: ApartmentSettlementsDto;
}

/**
 * `GET /api/admin/apartments/{hoaId}/{apartmentId}` with the settlement
 * selection of the address. A 404 is the not-found view for a missing
 * apartment or a settlement selection outside the apartment.
 */
export function useApartmentDetail() {
  const { hoaId, apartmentId } = useParams<{
    hoaId: string;
    apartmentId: string;
  }>();
  const searchParams = useSearchParams();
  const query = settlementSelectionQuery(searchParams);

  const read = useApiData<ApartmentDetailResponse>(
    `/api/admin/apartments/${hoaId}/${apartmentId}${query ? `?${query}` : ''}`
  );

  if (read.error && isApiNotFoundError(read.error)) {
    throwNotFound();
  }
  if (read.error && !isApiForbidden(read.error)) {
    throw read.error;
  }

  const { settlements, ...apartment } = read.data ?? {};
  return {
    apartment: read.data ? (apartment as ApartmentDetailDto) : undefined,
    settlements,
    isLoading: read.isLoading,
    detailError: read.error,
    settlementsError: read.error,
  } as const;
}
