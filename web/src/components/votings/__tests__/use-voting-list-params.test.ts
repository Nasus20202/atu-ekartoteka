import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';

import { useVotingListParams } from '@/components/votings/use-voting-list-params';
import { resetAddressSearch } from '@/platform/router/address-search';

const PATH = '/admin/votings';

const open = (query = '') => {
  window.history.replaceState(null, '', `${PATH}${query}`);
};

const params = (query = '') => {
  open(query);
  return renderHook(() => useVotingListParams()).result.current;
};

describe('useVotingListParams', () => {
  beforeEach(() => {
    resetAddressSearch();
    open();
  });

  it('removes an emptied filter and keeps the rest', () => {
    const current = params('?hoa=h1&status=ACTIVE&sort=title');

    act(() => current.setHoa(''));

    expect(window.location.search).toBe('?status=ACTIVE&sort=title');
  });

  it('clears both filters but not the order', () => {
    const current = params('?hoa=h1&status=ACTIVE&sort=title');

    act(() => current.clearFilters());

    expect(window.location.search).toBe('?sort=title');
  });

  it('puts the order into the address', () => {
    const current = params();

    act(() => current.setSort({ key: 'title', direction: 'asc' }));

    expect(window.location.search).toBe('?sort=title&order=asc');
  });
});
