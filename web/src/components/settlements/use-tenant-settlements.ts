import { settlementSelectionQuery } from '@/components/settlements/settlement-search-params';
import type {
  DefaultApartmentResponse,
  TenantSettlementsResponse,
} from '@/lib/settlements/dto/tenant-settlements-dto';
import { useApiData } from '@/pages/dashboard/use-api-data';
import { useParams, useSearchParams } from '@/platform/router/hooks';

/**
 * The settlements of the apartment of the address, with the selection the
 * address names (`period`, `year`, `meter`, `readingSort`, `readingOrder`).
 * One query read per address; the tab of the view is client state and not sent.
 */
export function useTenantSettlements() {
  const { apartmentId } = useParams<{ apartmentId: string }>();
  const searchParams = useSearchParams();
  const query = settlementSelectionQuery(searchParams);
  const path = `/api/settlements/apartments/${apartmentId}${query ? `?${query}` : ''}`;

  return useApiData<TenantSettlementsResponse>(path);
}

export function useDefaultApartment() {
  return useApiData<DefaultApartmentResponse>(
    '/api/settlements/default-apartment'
  );
}
