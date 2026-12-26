import {
  settlementSelectionQuery,
  useSettlementSearch,
} from '@/components/settlements/settlement-search-params';
import type {
  DefaultApartmentResponse,
  TenantSettlementsResponse,
} from '@/lib/settlements/dto/tenant-settlements-dto';
import { useApiData } from '@/pages/dashboard/use-api-data';
import { useParams } from '@/platform/router/hooks';

/**
 * The settlements of the apartment of the address, with the records the
 * address selects (`period`, `year`). One query read per address; the tab of
 * the view and the readings table state are client state and not sent. The
 * previous read stays on screen while a new selection loads, so a changed
 * period does not blink the section; a read of another apartment never shows
 * under the address that names this one.
 */
export function useTenantSettlements() {
  const { apartmentId } = useParams<{ apartmentId: string }>();
  const query = settlementSelectionQuery(useSettlementSearch());
  const path = `/api/settlements/apartments/${apartmentId}${query ? `?${query}` : ''}`;

  const { data, error, isLoading } = useApiData<TenantSettlementsResponse>(
    path,
    { keepPreviousData: true }
  );

  const current = data?.apartment.id === apartmentId ? data : undefined;

  return {
    data: current,
    error,
    isLoading: isLoading || (data !== undefined && current === undefined),
  } as const;
}

export function useDefaultApartment() {
  return useApiData<DefaultApartmentResponse>(
    '/api/settlements/default-apartment'
  );
}
