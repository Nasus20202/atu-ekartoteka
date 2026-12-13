import {
  createColumnHelper,
  type OnChangeFn,
  type RowData,
  rowSortingFeature,
  type SortingState,
  tableFeatures,
} from '@tanstack/react-table';

import type { SortState } from '@/lib/shared/utils/sort';

export const SORTABLE_TABLE_FEATURES = tableFeatures({ rowSortingFeature });
export type SortableTableFeatures = typeof SORTABLE_TABLE_FEATURES;

/** Column helper bound to the sortable table features, for one row type. */
export function sortableColumnHelper<TData extends RowData>() {
  return createColumnHelper<SortableTableFeatures, TData>();
}

interface UseTableSortingOptions<TSortKey extends string> {
  sort: SortState<TSortKey> | null;
  onSort: (sort: SortState<TSortKey>) => void;
}

/**
 * Controlled sorting for `useTable`. The sort is owned by the server (the URL
 * or the list query), so the table only reports header clicks. Clicks cycle
 * asc -> desc -> asc.
 */
export function useTableSorting<TSortKey extends string>({
  sort,
  onSort,
}: UseTableSortingOptions<TSortKey>) {
  const sorting: SortingState = sort
    ? [{ id: sort.key, desc: sort.direction === 'desc' }]
    : [];

  const handleSortingChange: OnChangeFn<SortingState> = (updater) => {
    const next = typeof updater === 'function' ? updater(sorting) : updater;
    const [first] = next;
    if (first) {
      onSort({
        key: first.id as TSortKey,
        direction: first.desc ? 'desc' : 'asc',
      });
    }
  };

  return {
    manualSorting: true,
    // Starts ascending, as the server-side sort does
    sortDescFirst: false,
    enableSortingRemoval: false,
    state: { sorting },
    onSortingChange: handleSortingChange,
  } as const;
}
