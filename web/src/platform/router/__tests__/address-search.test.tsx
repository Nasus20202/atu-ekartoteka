import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';

import {
  resetAddressSearch,
  useAddressBase,
  useSearchString,
  writeAddressSearch,
} from '@/platform/router/address-search';

const PATH = '/dashboard/settlements/a1';

const open = (query = '') => {
  window.history.replaceState(null, '', `${PATH}${query}`);
};

describe('address search', () => {
  beforeEach(() => {
    resetAddressSearch();
    open();
  });

  it('reads the query of the address bar outside a router', () => {
    open('?period=u1');
    const { result } = renderHook(() => useSearchString());

    expect(result.current).toBe('?period=u1');
  });

  it('reads the base of the address bar outside a router', () => {
    open('?period=u1');
    const { result } = renderHook(() => useAddressBase());

    expect(result.current).toBe(`${PATH}?period=u1`);
  });

  it('writes values into the address, keeping the other parameters', () => {
    open('?period=u1');
    const { result } = renderHook(() => ({
      base: useAddressBase(),
      search: useSearchString(),
    }));

    act(() =>
      writeAddressSearch(
        { meter: 'CW 01', readingSort: 'endDate' },
        result.current.base
      )
    );

    expect(result.current.search).toBe(
      '?period=u1&meter=CW+01&readingSort=endDate'
    );
    expect(window.location.search).toBe(
      '?period=u1&meter=CW+01&readingSort=endDate'
    );
  });

  it('removes a parameter given an empty or null value', () => {
    open('?period=u1&meter=CW+01');
    const { result } = renderHook(() => ({
      base: useAddressBase(),
      search: useSearchString(),
    }));

    act(() => writeAddressSearch({ meter: null }, result.current.base));

    expect(result.current.search).toBe('?period=u1');
  });

  it('merges a second write over the first one', () => {
    const { result } = renderHook(() => ({
      base: useAddressBase(),
      search: useSearchString(),
    }));

    act(() =>
      writeAddressSearch({ readingSort: 'endDate' }, result.current.base)
    );
    act(() => writeAddressSearch({ readingOrder: 'asc' }, result.current.base));

    expect(result.current.search).toBe('?readingSort=endDate&readingOrder=asc');
  });

  it('leaves the bare path without parameters', () => {
    open('?period=u1');
    const { result } = renderHook(() => ({
      base: useAddressBase(),
      search: useSearchString(),
    }));

    act(() => writeAddressSearch({ period: null }, result.current.base));

    expect(result.current.search).toBe('');
    expect(window.location.pathname).toBe(PATH);
    expect(window.location.search).toBe('');
  });

  it('steps aside when the location moves to another address', () => {
    const { result } = renderHook(() => ({
      base: useAddressBase(),
      search: useSearchString(),
    }));

    act(() => writeAddressSearch({ meter: 'CW 01' }, result.current.base));
    expect(result.current.search).toBe('?meter=CW+01');

    // A router navigation re-parses the address as it is
    act(() => {
      window.history.replaceState(null, '', `${PATH}?period=u2`);
      window.dispatchEvent(new PopStateEvent('popstate'));
    });

    expect(result.current.search).toBe('?period=u2');
  });
});
