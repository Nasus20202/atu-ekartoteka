import {
  settlementSelectionQuery,
  useSettlementSearch,
} from '@/components/settlements/settlement-search-params';
import type { ApartmentDetailDto } from '@/lib/apartments/dto/apartment-dto';
import type { ApartmentSettlementsDto } from '@/lib/settlements/dto/settlement-view-dto';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { useParams } from '@/platform/router/hooks';

/** The admin apartment detail with its settlements in one read. */
interface ApartmentDetailResponse extends ApartmentDetailDto {
  settlements: ApartmentSettlementsDto;
}

/**
 * `GET /api/admin/apartments/{hoaId}/{apartmentId}` with the record selection
 * of the address (`period`, `year`); the readings table state stays in the
 * browser. A 404 is the not-found view for a missing apartment or a selection
 * outside the apartment. The previous read stays on screen while a new
 * selection loads, but a read of another apartment never shows under the
 * address that names this one.
 */
export function useApartmentDetail() {
  const { hoaId, apartmentId } = useParams<{
    hoaId: string;
    apartmentId: string;
  }>();
  const query = settlementSelectionQuery(useSettlementSearch());

  const read = useApiData<ApartmentDetailResponse>(
    `/api/admin/apartments/${hoaId}/${apartmentId}${query ? `?${query}` : ''}`,
    { keepPreviousData: true }
  );

  if (read.error && isApiNotFoundError(read.error)) {
    throwNotFound();
  }
  if (read.error && !isApiForbidden(read.error)) {
    throw read.error;
  }

  const current = read.data?.id === apartmentId ? read.data : undefined;
  const { settlements, ...apartment } = current ?? {};

  return {
    apartment: current ? (apartment as ApartmentDetailDto) : undefined,
    settlements,
    isLoading: read.isLoading || (read.data !== undefined && !current),
    detailError: read.error,
    settlementsError: read.error,
  } as const;
}
