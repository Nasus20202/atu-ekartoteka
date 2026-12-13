import { useTable } from '@tanstack/react-table';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { SortableTableHeader } from '@/components/ui/sortable-table-header';
import { Table } from '@/components/ui/table';
import {
  SORTABLE_TABLE_FEATURES,
  sortableColumnHelper,
  useTableSorting,
} from '@/hooks/use-table-sorting';

type Row = { name: string; count: number };

const helper = sortableColumnHelper<Row>();
const COLUMNS = helper.columns([
  helper.accessor('name', { header: 'Nazwa' }),
  helper.accessor('count', { id: 'count', header: 'Liczba' }),
  helper.display({ id: 'actions', header: '' }),
]);

function Harness({
  sort,
  onSort,
}: {
  sort: { key: 'name' | 'count'; direction: 'asc' | 'desc' } | null;
  onSort: (next: { key: string; direction: 'asc' | 'desc' }) => void;
}) {
  const table = useTable({
    features: SORTABLE_TABLE_FEATURES,
    columns: COLUMNS,
    data: [{ name: 'Anna', count: 2 }],
    getRowId: (row) => row.name,
    ...useTableSorting({ sort, onSort }),
  });

  return (
    <Table>
      <SortableTableHeader table={table} />
    </Table>
  );
}

describe('SortableTableHeader', () => {
  it('renders a sort button with its direction for each sortable column', () => {
    render(
      <Harness sort={{ key: 'count', direction: 'desc' }} onSort={vi.fn()} />
    );

    expect(screen.getByRole('columnheader', { name: 'Nazwa' })).toHaveAttribute(
      'aria-sort',
      'none'
    );
    expect(
      screen.getByRole('columnheader', { name: 'Liczba' })
    ).toHaveAttribute('aria-sort', 'descending');
  });

  it('keeps a plain head for a column that cannot be sorted', () => {
    render(<Harness sort={null} onSort={vi.fn()} />);

    const headers = screen.getAllByRole('columnheader');

    expect(headers).toHaveLength(3);
    expect(headers[2].querySelector('button')).toBeNull();
  });

  it('reports the clicked column to the caller', async () => {
    const user = userEvent.setup();
    const onSort = vi.fn();
    render(<Harness sort={null} onSort={onSort} />);

    await user.click(screen.getByRole('button', { name: 'Nazwa' }));

    expect(onSort).toHaveBeenCalledWith({ key: 'name', direction: 'asc' });
  });
});
