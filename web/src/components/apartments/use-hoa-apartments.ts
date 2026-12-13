import { useCallback, useState } from 'react';

import {
  type InfinitePage,
  type PageFetcher,
  useInfiniteList,
} from '@/hooks/use-infinite-list';
import { useSearchParamsUpdate } from '@/hooks/use-search-params-update';
import type {
  ApartmentSummaryDto,
  HoaApartmentsResponse,
  HomeownersAssociationNoticeDto,
} from '@/lib/apartments/dto/apartment-dto';
import type { ApartmentSortKey, SortState } from '@/lib/shared/utils/sort';
import { fetchJson } from '@/platform/api/fetch-json';
import { useSearchParams } from '@/platform/router/hooks';

const PAGE_SIZE = 20;

const getApartmentId = (apartment: ApartmentSummaryDto) => apartment.id;

export interface HoaApartmentsInitialData {
  hoa: HomeownersAssociationNoticeDto | null;
  page: InfinitePage<ApartmentSummaryDto>;
}

/**
 * Infinitely scrolled list of a HOA's apartments, filtered by the URL query.
 * `initial` is the first page for the URL query at mount, when the caller
 * already has it; the SPA page leaves it out and the first page is one read.
 * `hoaMissing` is true once a page answered without its HOA.
 */
export function useHoaApartments(
  hoaId: string,
  initial?: HoaApartmentsInitialData
) {
  const searchParams = useSearchParams();
  const { update } = useSearchParamsUpdate();

  const search = searchParams.get('search') || '';
  const activeOnly = searchParams.get('activeOnly') === 'true';

  const [hoa, setHoa] = useState<HomeownersAssociationNoticeDto | null>(
    initial?.hoa ?? null
  );
  const [hoaKnown, setHoaKnown] = useState(initial !== undefined);
  const [sort, setSort] = useState<SortState<ApartmentSortKey> | null>(null);

  const fetchPage = useCallback<PageFetcher<ApartmentSummaryDto>>(
    async (page) => {
      const urlParams = new URLSearchParams({
        page: page.toString(),
        limit: PAGE_SIZE.toString(),
        search,
        activeOnly: activeOnly.toString(),
        hoaId,
      });
      if (sort) {
        urlParams.set('sort', sort.key);
        urlParams.set('order', sort.direction);
      }
      const data = await fetchJson<HoaApartmentsResponse>(
        `/api/admin/apartments?${urlParams}`
      );
      setHoaKnown(true);
      if (data.hoa) setHoa(data.hoa);
      return { items: data.apartments, ...data.pagination };
    },
    [activeOnly, hoaId, search, sort]
  );

  const list = useInfiniteList({
    fetchPage,
    queryKey: `${hoaId}|${search}|${activeOnly}|${sort?.key ?? ''}|${sort?.direction ?? ''}`,
    getId: getApartmentId,
    initialPage: initial?.page,
  });

  const updateURL = (updates: Record<string, string | null>) => {
    update({ page: null, ...updates });
  };

  return {
    ...list,
    apartments: list.items,
    hoa,
    hoaMissing: hoaKnown && hoa === null,
    search,
    activeOnly,
    updateURL,
    sort,
    setSort,
  };
}
