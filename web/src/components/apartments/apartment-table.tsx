import { useTable } from '@tanstack/react-table';
import { ChevronRight } from 'lucide-react';

import {
  ApartmentStatusBadge,
  DuplicateAddressBadge,
} from '@/components/apartments/apartment-badges';
import { buildAddressKey } from '@/components/apartments/apartment-list-utils';
import { SortableTableHeader } from '@/components/ui/sortable-table-header';
import { Table, TableBody, TableCell, TableRow } from '@/components/ui/table';
import {
  SORTABLE_TABLE_FEATURES,
  sortableColumnHelper,
  useTableSorting,
} from '@/hooks/use-table-sorting';
import type { ApartmentSummaryDto } from '@/lib/apartments/dto/apartment-dto';
import { cn, formatSharePercent } from '@/lib/shared/utils';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import type { ApartmentSortKey, SortState } from '@/lib/shared/utils/sort';
import { Link } from '@/platform/router/link';

const HEAD_CLASSES: Record<string, string | undefined> = {
  share: 'text-right',
};
const CELL_CLASSES: Record<string, string | undefined> = {
  label: 'whitespace-nowrap font-medium',
  owner: 'max-w-[16rem] truncate text-muted-foreground',
  share: 'text-right tabular-nums',
  chevron: 'w-8 text-muted-foreground',
};

interface ApartmentTableProps {
  apartments: ApartmentSummaryDto[];
  hoaId: string;
  duplicateAddresses: Set<string>;
  sort: SortState<ApartmentSortKey> | null;
  onSort: (sort: SortState<ApartmentSortKey> | null) => void;
}

export function ApartmentTable({
  apartments,
  hoaId,
  duplicateAddresses,
  sort,
  onSort,
}: ApartmentTableProps) {
  const helper = sortableColumnHelper<ApartmentSummaryDto>();
  const table = useTable({
    features: SORTABLE_TABLE_FEATURES,
    columns: helper.columns([
      helper.accessor((apartment) => formatApartmentLabel(apartment), {
        id: 'label',
        header: 'Adres',
        cell: ({ row }) => (
          <Link
            href={`/admin/apartments/${hoaId}/${row.original.id}`}
            className="after:absolute after:inset-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
          >
            {formatApartmentLabel(row.original)}
          </Link>
        ),
      }),
      helper.accessor('owner', { header: 'Właściciel' }),
      helper.accessor('shareRatio', {
        id: 'share',
        header: 'Udział',
        cell: (info) => formatSharePercent(info.getValue()) ?? '-',
      }),
      helper.accessor('isActive', {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => {
          const { original: apartment } = row;
          const isDuplicate =
            apartment.isActive &&
            duplicateAddresses.has(buildAddressKey(apartment));

          return (
            <div className="flex flex-wrap items-center gap-2">
              <ApartmentStatusBadge isActive={apartment.isActive} />
              {isDuplicate && <DuplicateAddressBadge />}
            </div>
          );
        },
      }),
      helper.display({
        id: 'chevron',
        header: '',
        cell: () => <ChevronRight className="h-4 w-4" />,
      }),
    ]),
    data: apartments,
    getRowId: (apartment) => apartment.id,
    ...useTableSorting({ sort, onSort }),
  });

  return (
    <div className="rounded-md border bg-card">
      <Table>
        <SortableTableHeader
          table={table}
          headClassName={(id) => HEAD_CLASSES[id]}
        />
        <TableBody>
          {table.getRowModel().rows.map((row) => (
            <TableRow
              key={row.id}
              className={cn(
                'relative',
                !row.original.isActive && 'opacity-60 grayscale'
              )}
            >
              {row.getAllCells().map((cell) => (
                <TableCell
                  key={cell.id}
                  className={CELL_CLASSES[cell.column.id]}
                >
                  <table.FlexRender cell={cell} />
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
