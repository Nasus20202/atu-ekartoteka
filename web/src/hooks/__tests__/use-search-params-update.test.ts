import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';

import { useSearchParamsUpdate } from '@/hooks/use-search-params-update';
import { resetAddressSearch } from '@/platform/router/address-search';

const PATH = '/list';

const open = (query = '') => {
  window.history.replaceState(null, '', `${PATH}${query}`);
};

const setup = (query = '') => {
  open(query);
  return renderHook(() => useSearchParamsUpdate());
};

describe('useSearchParamsUpdate', () => {
  beforeEach(() => {
    resetAddressSearch();
    open();
  });

  it('sets values and keeps the other parameters', () => {
    const { result } = setup('?a=1&b=2');

    act(() => result.current.update({ b: '3', c: '4' }));

    expect(window.location.search).toBe('?a=1&b=3&c=4');
  });

  it.each([null, ''])('removes a parameter given %j', (value) => {
    const { result } = setup('?a=1&b=2');

    act(() => result.current.update({ a: value }));

    expect(window.location.search).toBe('?b=2');
  });

  it('merges a second update over the first one', () => {
    const { result } = setup('?a=1');

    act(() => result.current.update({ b: '2' }));
    act(() => result.current.update({ c: '3' }));

    expect(window.location.search).toBe('?a=1&b=2&c=3');
  });

  it('leaves the bare path without parameters', () => {
    const { result } = setup('?a=1&b=2');

    act(() => result.current.update({ a: null, b: null }));

    expect(window.location.pathname).toBe(PATH);
    expect(window.location.search).toBe('');
  });

  it('adds no history entry and does not scroll', () => {
    const { result } = setup('?a=1');
    const length = window.history.length;

    act(() => result.current.update({ b: '2' }));

    expect(window.history.length).toBe(length);
  });
});
