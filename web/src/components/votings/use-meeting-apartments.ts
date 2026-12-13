import { useDebouncedValue } from '@tanstack/react-pacer';
import {
  keepPreviousData,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { useState } from 'react';

import type { MeetingApartmentDto } from '@/lib/voting/dto/meeting-apartment-dto';
import { fetchJson, QUERY_OPTIONS } from '@/platform/api';

const APARTMENT_SEARCH_DEBOUNCE_MS = 200;
const KEY = 'voting-meeting-apartments';

async function fetchApartments([, votingId, search]: readonly [
  string,
  string,
  string,
]): Promise<MeetingApartmentDto[]> {
  const data = await fetchJson<{ apartments: MeetingApartmentDto[] }>(
    `/api/admin/votings/${votingId}/apartments?${new URLSearchParams({ search })}`
  );
  return data.apartments;
}

/** Apartments without a ballot that match a typed text, searched by the database. */
export function useMeetingApartments(votingId: string) {
  const [search, setSearch] = useState('');
  const term = search.trim();
  const [debounced] = useDebouncedValue(term, {
    wait: APARTMENT_SEARCH_DEBOUNCE_MS,
  });
  const queryClient = useQueryClient();
  const { data, error, isLoading } = useQuery<
    MeetingApartmentDto[],
    Error,
    MeetingApartmentDto[],
    readonly [string, string, string]
  >({
    queryKey: [KEY, votingId, debounced],
    queryFn: ({ queryKey }) => fetchApartments(queryKey),
    placeholderData: keepPreviousData,
    ...QUERY_OPTIONS,
  });

  return {
    search,
    setSearch,
    options: data ?? [],
    // The options on screen do not answer the typed text yet
    pending: term !== debounced || isLoading,
    failed: error !== null,
    /** Reads every search again, after a ballot was added or removed */
    refresh: () =>
      queryClient.invalidateQueries({
        predicate: (query) =>
          Array.isArray(query.queryKey) && query.queryKey[0] === KEY,
      }),
  } as const;
}
