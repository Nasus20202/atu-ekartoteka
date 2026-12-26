import { useTable } from '@tanstack/react-table';

import { SortableTableHeader } from '@/components/ui/sortable-table-header';
import { Table, TableBody, TableCell, TableRow } from '@/components/ui/table';
import { VotingStatusBadge } from '@/components/votings/voting-status-badge';
import {
  SORTABLE_TABLE_FEATURES,
  sortableColumnHelper,
  useTableSorting,
} from '@/hooks/use-table-sorting';
import { formatDateTime } from '@/lib/shared/utils/format-date-time';
import type { SortState } from '@/lib/shared/utils/sort';
import type { VotingListItemDto } from '@/lib/voting/dto/voting-dto';
import { VOTING_PATHS } from '@/lib/voting/rules/voting-constants';
import {
  VOTING_SORT_LABELS,
  type VotingSortKey,
} from '@/lib/voting/rules/voting-list-query';
import { Link } from '@/platform/router';

const COUNT_COLUMNS = new Set<string>(['questions', 'ballots']);
const CELL_CLASSES: Record<string, string | undefined> = {
  title: 'font-medium',
  questions: 'text-right tabular-nums',
  ballots: 'text-right tabular-nums',
  endsAt: 'whitespace-nowrap tabular-nums',
  createdAt: 'whitespace-nowrap tabular-nums',
};

interface Props {
  votings: VotingListItemDto[];
  sort: SortState<VotingSortKey>;
  onSort: (sort: SortState<VotingSortKey>) => void;
}

const helper = sortableColumnHelper<VotingListItemDto>();
const COLUMNS = helper.columns([
  helper.accessor('title', {
    id: 'title',
    header: VOTING_SORT_LABELS.title,
    cell: ({ row }) => (
      <Link
        href={`${VOTING_PATHS.admin}/${row.original.id}`}
        className="rounded-sm underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        {row.original.title}
      </Link>
    ),
  }),
  helper.accessor('hoaName', {
    id: 'hoa',
    header: VOTING_SORT_LABELS.hoa,
  }),
  helper.accessor('status', {
    id: 'status',
    header: VOTING_SORT_LABELS.status,
    cell: (info) => <VotingStatusBadge status={info.getValue()} />,
  }),
  helper.accessor('questionCount', {
    id: 'questions',
    header: VOTING_SORT_LABELS.questions,
  }),
  helper.accessor('ballotCount', {
    id: 'ballots',
    header: VOTING_SORT_LABELS.ballots,
  }),
  helper.accessor('endsAt', {
    id: 'endsAt',
    header: VOTING_SORT_LABELS.endsAt,
    // A date column starts with the newest first, as the default order does
    sortDescFirst: true,
    cell: (info) => {
      const endsAt = info.getValue();
      return endsAt ? formatDateTime(endsAt) : '—';
    },
  }),
  helper.accessor('createdAt', {
    id: 'createdAt',
    header: VOTING_SORT_LABELS.createdAt,
    sortDescFirst: true,
    cell: (info) => formatDateTime(info.getValue()),
  }),
]);

export function AdminVotingsTable({ votings, sort, onSort }: Props) {
  const table = useTable({
    features: SORTABLE_TABLE_FEATURES,
    columns: COLUMNS,
    data: votings,
    getRowId: (voting) => voting.id,
    ...useTableSorting({ sort, onSort }),
  });

  return (
    <div className="rounded-md border bg-card">
      <Table aria-label="Głosowania" className="min-w-[900px]">
        <SortableTableHeader
          table={table}
          headClassName={(id) =>
            COUNT_COLUMNS.has(id) ? 'text-right' : undefined
          }
        />
        {/* Keyed so the rows animate in; the headers keep the focus */}
        <TableBody
          key={`${sort.key}-${sort.direction}`}
          className="motion-safe:animate-view-switch motion-reduce:animate-none"
        >
          {table.getRowModel().rows.map((row) => (
            <TableRow key={row.id}>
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
