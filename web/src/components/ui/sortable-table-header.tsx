import type { RowData, Table } from '@tanstack/react-table';

import { SortableTableHead } from '@/components/ui/sortable-table-head';
import { TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { SortableTableFeatures } from '@/hooks/use-table-sorting';

interface SortableTableHeaderProps<TData extends RowData> {
  table: Table<SortableTableFeatures, TData>;
  /** Classes of the head cell of a column, by column id. */
  headClassName?: (columnId: string) => string | undefined;
}

/** Header row of a table with sortable columns; columns without accessor keep a plain head. */
export function SortableTableHeader<TData extends RowData>({
  table,
  headClassName,
}: SortableTableHeaderProps<TData>) {
  return (
    <TableHeader>
      {table.getHeaderGroups().map((group) => (
        <TableRow key={group.id}>
          {group.headers.map((header) => {
            const { column } = header;
            const className = headClassName?.(column.id);
            const toggleSort = column.getToggleSortingHandler();

            if (!column.getCanSort() || !toggleSort) {
              return <TableHead key={header.id} className={className} />;
            }

            return (
              <SortableTableHead
                key={header.id}
                label={String(column.columnDef.header)}
                direction={column.getIsSorted() || null}
                onSort={toggleSort}
                className={className}
              />
            );
          })}
        </TableRow>
      ))}
    </TableHeader>
  );
}
