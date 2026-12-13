import { useTable } from '@tanstack/react-table';

import { SortableTableHeader } from '@/components/ui/sortable-table-header';
import { Table, TableBody, TableCell, TableRow } from '@/components/ui/table';
import type { EditMode } from '@/components/users/types';
import {
  UserActionMenu,
  type UserActionsProps,
} from '@/components/users/user-actions';
import { UserStatusBadge } from '@/components/users/user-status-badge';
import {
  SORTABLE_TABLE_FEATURES,
  sortableColumnHelper,
  useTableSorting,
} from '@/hooks/use-table-sorting';
import { APARTMENT_FORMS, pluralizePl } from '@/lib/shared/utils/pluralize';
import type { SortState, UserSortKey } from '@/lib/shared/utils/sort';
import type { UserDto } from '@/lib/users/dto/user-dto';

interface UsersTableProps {
  users: UserDto[];
  actionLoading: boolean;
  onOpenDialog: (user: UserDto, mode: EditMode) => void;
  onReject: (user: UserDto) => void;
  sort: SortState<UserSortKey> | null;
  onSort: (sort: SortState<UserSortKey> | null) => void;
}

const HEAD_CLASSES: Record<string, string | undefined> = {
  apartments: 'text-right',
  actions: 'w-8',
};
const CELL_CLASSES: Record<string, string | undefined> = {
  name: 'max-w-[14rem] truncate font-medium',
  email: 'max-w-[16rem] truncate text-muted-foreground',
  apartments: 'text-right tabular-nums',
};

function userActionsProps(
  user: UserDto,
  { actionLoading, onOpenDialog, onReject }: UsersTableProps
): UserActionsProps {
  return {
    user,
    actionLoading,
    onApprove: () => onOpenDialog(user, 'approve'),
    onAssignApartment: () => onOpenDialog(user, 'assign-apartment'),
    onChangeStatus: () => onOpenDialog(user, 'change-status'),
    onReject: () => onReject(user),
  };
}

export function UsersTable(props: UsersTableProps) {
  const helper = sortableColumnHelper<UserDto>();
  const table = useTable({
    features: SORTABLE_TABLE_FEATURES,
    columns: helper.columns([
      helper.accessor((user) => user.name || user.email, {
        id: 'name',
        header: 'Użytkownik',
      }),
      helper.accessor('email', { header: 'E-mail' }),
      helper.accessor('status', {
        header: 'Status',
        cell: (info) => <UserStatusBadge status={info.getValue()} />,
      }),
      helper.accessor((user) => user.apartments?.length ?? 0, {
        id: 'apartments',
        header: 'Mieszkania',
        cell: (info) => {
          const count = info.getValue();
          return `${count} ${pluralizePl(count, APARTMENT_FORMS)}`;
        },
      }),
      helper.display({
        id: 'actions',
        header: '',
        cell: ({ row }) => (
          <UserActionMenu {...userActionsProps(row.original, props)} />
        ),
      }),
    ]),
    data: props.users,
    getRowId: (user) => user.id,
    ...useTableSorting({ sort: props.sort, onSort: props.onSort }),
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
