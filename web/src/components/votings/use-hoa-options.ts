import { useDebouncedValue } from '@tanstack/react-pacer';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';

import { fetchJson, QUERY_OPTIONS } from '@/platform/api';

const HOA_SEARCH_DEBOUNCE_MS = 200;

export interface HoaOption {
  id: string;
  name: string;
}

async function fetchHoaOptions([, search]: readonly [string, string]): Promise<
  HoaOption[]
> {
  const data = await fetchJson<{ homeownersAssociations: HoaOption[] }>(
    `/api/admin/hoa?${new URLSearchParams({ search })}`
  );
  return data.homeownersAssociations;
}

/**
 * Associations matching a typed text, searched by the database. `all` is the
 * whole list from the server, shown while nothing is typed.
 */
export function useHoaOptions(all: HoaOption[]) {
  const [search, setSearch] = useState('');
  const term = search.trim();
  const [debounced] = useDebouncedValue(term, { wait: HOA_SEARCH_DEBOUNCE_MS });

  const { data, error, isLoading } = useQuery<
    HoaOption[],
    Error,
    HoaOption[],
    readonly [string, string]
  >({
    queryKey: ['voting-hoa-options', debounced],
    queryFn: ({ queryKey }) => fetchHoaOptions(queryKey),
    enabled: Boolean(term && debounced),
    placeholderData: keepPreviousData,
    ...QUERY_OPTIONS,
  });

  return {
    search,
    setSearch,
    options: term ? (data ?? all) : all,
    // The options on screen do not answer the typed text yet
    pending: Boolean(term) && (term !== debounced || isLoading),
    failed: Boolean(term) && error !== null,
  } as const;
}
