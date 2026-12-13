import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query';
import { useCallback, useState } from 'react';

import { QUERY_OPTIONS } from '@/platform/api';

const LOAD_MORE_FAILED = 'Nie udało się wczytać kolejnych pozycji';

const FIRST_PAGE = 1;

export interface InfinitePage<T> {
  items: T[];
  page: number;
  totalPages: number;
  total?: number;
}

export type PageFetcher<T> = (page: number) => Promise<InfinitePage<T>>;

interface UseInfiniteListOptions<T> {
  fetchPage: PageFetcher<T>;
  queryKey: string;
  getId: (item: T) => string;
  /** First page of `queryKey` loaded on the server, so the mount does not fetch it. */
  initialPage?: InfinitePage<T>;
}

function mergeUnique<T>(items: T[], getId: (item: T) => string): T[] {
  const seen = new Set<string>();
  return items.filter((item) => {
    const id = getId(item);
    if (seen.has(id)) return false;
    seen.add(id);
    return true;
  });
}

/** Accumulates pages of a paginated API; starts over whenever `queryKey` changes. */
export function useInfiniteList<T>({
  fetchPage,
  queryKey,
  getId,
  initialPage,
}: UseInfiniteListOptions<T>) {
  const [initialKey] = useState(() =>
    initialPage !== undefined ? queryKey : null
  );
  const startsFromServer = initialPage !== undefined && queryKey === initialKey;

  const {
    data,
    error,
    isLoading,
    isFetchingNextPage,
    hasNextPage,
    fetchNextPage,
    refetch,
  } = useInfiniteQuery({
    queryKey: [queryKey],
    queryFn: ({ pageParam }) => fetchPage(pageParam),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: (lastPage) =>
      lastPage.page < lastPage.totalPages ? lastPage.page + 1 : undefined,
    placeholderData: keepPreviousData,
    ...QUERY_OPTIONS,
    // The list owns its retry (the retry button); a failed page must not
    // silently fetch again behind it.
    retry: false,
    initialData:
      startsFromServer && initialPage
        ? { pages: [initialPage], pageParams: [FIRST_PAGE] }
        : undefined,
    staleTime: startsFromServer ? Infinity : QUERY_OPTIONS.staleTime,
  });

  const pages = data?.pages ?? [];
  const items = mergeUnique(
    pages.flatMap((page) => page.items),
    getId
  );
  const last = pages[pages.length - 1];
  const loading = isLoading && items.length === 0;
  // A first page that failed can be requested again like any later page
  const hasMore =
    !isLoading && (last === undefined ? error !== null : hasNextPage);

  const loadMore = useCallback(() => {
    if (!hasMore) return;
    // Joins the request already in flight instead of starting a second one.
    void fetchNextPage({ cancelRefetch: false });
  }, [hasMore, fetchNextPage]);

  const refresh = useCallback(async () => {
    await refetch();
  }, [refetch]);

  return {
    items,
    total: last?.total ?? null,
    loading,
    loadingMore: isFetchingNextPage,
    hasMore,
    error: error ? LOAD_MORE_FAILED : null,
    loadMore,
    refresh,
  };
}
