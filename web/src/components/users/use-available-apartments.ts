import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';

import type { ApartmentSummaryDto } from '@/lib/apartments/dto/apartment-dto';
import type { UserDto } from '@/lib/users/dto/user-dto';
import { fetchJson } from '@/platform/api/fetch-json';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

const APARTMENT_FETCH_LIMIT = 100000;
const SEARCH_DEBOUNCE_MS = 300;
const NO_APARTMENTS: ApartmentSummaryDto[] = [];

type AvailableApartmentsKey = readonly [string, string, string];

interface AvailableApartments {
  apartments: ApartmentSummaryDto[];
  failed: boolean;
  loading: boolean;
}

async function fetchAvailableApartments([
  ,
  userId,
  search,
]: AvailableApartmentsKey): Promise<ApartmentSummaryDto[]> {
  const params = new URLSearchParams({
    page: '1',
    limit: String(APARTMENT_FETCH_LIMIT),
    activeOnly: 'false',
    assignableTo: userId,
  });
  if (search) {
    params.set('search', search);
  }

  const data = await fetchJson<{ apartments: ApartmentSummaryDto[] }>(
    `/api/admin/apartments?${params}`
  );
  return data.apartments;
}

function useDebounced(value: string): string {
  const [debounced, setDebounced] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [value]);

  return debounced;
}

/**
 * Apartments the selected user can be assigned, filtered by the database.
 * `loading` is true only until the first list arrives; a new search keeps the
 * previous list on screen while the next one loads.
 */
export function useAvailableApartments(
  selectedUser: UserDto | null,
  search: string
): AvailableApartments {
  const userId = selectedUser?.id;
  const debouncedSearch = useDebounced(search.trim());

  // Not suspense: it hands React a new promise on every render
  const { data, error } = useQuery<
    ApartmentSummaryDto[],
    Error,
    ApartmentSummaryDto[],
    AvailableApartmentsKey
  >({
    queryKey: (userId
      ? ['available-apartments', userId, debouncedSearch]
      : []) as AvailableApartmentsKey,
    queryFn: ({ queryKey }) => fetchAvailableApartments(queryKey),
    enabled: Boolean(userId),
    placeholderData: keepPreviousData,
    ...QUERY_OPTIONS,
  });
  const failed = error !== null;

  return {
    apartments: data ?? NO_APARTMENTS,
    failed,
    loading: Boolean(userId) && !data && !failed,
  };
}
