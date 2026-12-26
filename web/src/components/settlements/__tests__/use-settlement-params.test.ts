import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';

import { useSettlementParams } from '@/components/settlements/use-settlement-params';
import { resetAddressSearch } from '@/platform/router/address-search';

const PATH = '/dashboard/settlements/a1';

const open = (query = '') => {
  window.history.replaceState(null, '', `${PATH}${query}`);
};

describe('useSettlementParams', () => {
  beforeEach(() => {
    resetAddressSearch();
    open();
  });

  it('replaces one parameter and keeps the others', () => {
    open('?period=u1&year=r1');
    const { result } = renderHook(() => useSettlementParams());

    act(() => result.current.select('period', 'u2'));

    expect(window.location.search).toBe('?period=u2&year=r1');
  });

  it('sets several parameters at once and removes the null ones', () => {
    open('?period=u1&year=r1');
    const { result } = renderHook(() => useSettlementParams());

    act(() =>
      result.current.update({ year: null, readingSort: 'consumption' })
    );

    expect(window.location.search).toBe('?period=u1&readingSort=consumption');
  });
});
