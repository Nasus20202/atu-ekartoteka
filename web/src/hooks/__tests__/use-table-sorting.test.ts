import { renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { useTableSorting } from '@/hooks/use-table-sorting';

type Key = 'name' | 'email';

function renderSorting(sort: { key: Key; direction: 'asc' | 'desc' } | null) {
  const onSort = vi.fn();
  const { result } = renderHook(() => useTableSorting<Key>({ sort, onSort }));
  return { options: result.current, onSort };
}

describe('useTableSorting', () => {
  it('reports no sorting when the list is unsorted', () => {
    const { options } = renderSorting(null);

    expect(options.state.sorting).toEqual([]);
  });

  it('maps the sort state to the first table sorting entry', () => {
    const { options } = renderSorting({ key: 'email', direction: 'desc' });

    expect(options.state.sorting).toEqual([{ id: 'email', desc: true }]);
  });

  it('reports the next sort state with the key and direction', () => {
    const { options, onSort } = renderSorting({
      key: 'name',
      direction: 'asc',
    });

    options.onSortingChange([{ id: 'name', desc: true }]);

    expect(onSort).toHaveBeenCalledWith({ key: 'name', direction: 'desc' });
  });

  it('starts with ascending order on a new column', () => {
    const { options, onSort } = renderSorting(null);

    options.onSortingChange([{ id: 'email', desc: false }]);

    expect(onSort).toHaveBeenCalledWith({ key: 'email', direction: 'asc' });
  });

  it('accepts an updater function as TanStack does', () => {
    const { options, onSort } = renderSorting({
      key: 'name',
      direction: 'asc',
    });

    options.onSortingChange((current) => [
      { id: current[0].id, desc: !current[0].desc },
    ]);

    expect(onSort).toHaveBeenCalledWith({ key: 'name', direction: 'desc' });
  });

  it('ignores an empty sorting update', () => {
    const { options, onSort } = renderSorting({
      key: 'name',
      direction: 'asc',
    });

    options.onSortingChange([]);

    expect(onSort).not.toHaveBeenCalled();
  });
});
