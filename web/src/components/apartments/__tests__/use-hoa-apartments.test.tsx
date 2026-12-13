import { act, renderHook, waitFor } from '@testing-library/react';
import { type ReactNode, useEffect } from 'react';
import { MemoryRouter, useLocation, useNavigate } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  buildAddressKey,
  computeDuplicateActiveAddresses,
} from '@/components/apartments/apartment-list-utils';
import { useHoaApartments } from '@/components/apartments/use-hoa-apartments';

const navigation: { current: (url: string) => void } = { current: () => {} };
const location: { current: string } = { current: '' };

function Capture() {
  const navigate = useNavigate();
  const search = useLocation().search;
  useEffect(() => {
    navigation.current = navigate;
    location.current = search;
  }, [navigate, search]);
  return null;
}

function wrapper(path: string) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <MemoryRouter initialEntries={[path]}>
        <Capture />
        {children}
      </MemoryRouter>
    );
  };
}

const hoa = { id: 'hoa-1', externalId: 'W1', name: 'Wspólnota' };

const apartment = (id: string, number = id) => ({
  id,
  address: 'Testowa',
  building: 'A',
  number,
  isActive: true,
});

function pageBody(page: number, ids: string[], totalPages = 2) {
  return {
    apartments: ids.map((id) => apartment(id)),
    pagination: { page, limit: 20, total: 21, totalPages },
    hoa,
  };
}

function stubFetch(...bodies: object[]) {
  const fetchMock = vi.fn();
  for (const body of bodies) {
    fetchMock.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve(body),
    });
  }
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

const requestedUrl = (fetchMock: ReturnType<typeof vi.fn>, call = 0) =>
  fetchMock.mock.calls[call][0];

describe('useHoaApartments', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('loads the first page for the query in the URL', async () => {
    const fetchMock = stubFetch(pageBody(1, ['apt-1']));

    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1?search=17&activeOnly=true'),
    });

    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(requestedUrl(fetchMock)).toBe(
      '/api/admin/apartments?page=1&limit=20&search=17&activeOnly=true&hoaId=hoa-1'
    );
    expect(result.current.apartments.map((a) => a.id)).toEqual(['apt-1']);
    expect(result.current.total).toBe(21);
    expect(result.current.hoa).toEqual(hoa);
    expect(result.current.hoaMissing).toBe(false);
    expect(result.current.search).toBe('17');
    expect(result.current.activeOnly).toBe(true);
  });

  it('ignores a legacy page parameter', async () => {
    const fetchMock = stubFetch(pageBody(1, ['apt-1']));

    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1?page=3'),
    });

    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(requestedUrl(fetchMock)).toBe(
      '/api/admin/apartments?page=1&limit=20&search=&activeOnly=false&hoaId=hoa-1'
    );
  });

  it('appends the next page and highlights duplicates across pages', async () => {
    const fetchMock = stubFetch(pageBody(1, ['apt-1']), {
      ...pageBody(2, []),
      apartments: [apartment('apt-2', 'apt-1')],
    });
    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1'),
    });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => result.current.loadMore());
    await waitFor(() => expect(result.current.apartments).toHaveLength(2));

    expect(requestedUrl(fetchMock, 1)).toContain('page=2');
    expect(result.current.hasMore).toBe(false);
    expect([
      ...computeDuplicateActiveAddresses(result.current.apartments),
    ]).toEqual([buildAddressKey(apartment('apt-1'))]);
  });

  it('restarts from the first page when the search changes', async () => {
    const fetchMock = stubFetch(
      pageBody(1, ['apt-1']),
      pageBody(1, ['apt-9'], 1)
    );
    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1'),
    });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => {
      navigation.current('/admin/apartments/hoa-1?search=9');
    });

    await waitFor(() =>
      expect(result.current.apartments.map((a) => a.id)).toEqual(['apt-9'])
    );
    expect(requestedUrl(fetchMock, 1)).toContain('page=1&limit=20&search=9');
  });

  it('sends the chosen sort to the API', async () => {
    const fetchMock = stubFetch(pageBody(1, ['apt-1']), pageBody(1, ['apt-1']));
    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1'),
    });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => result.current.setSort({ key: 'owner', direction: 'desc' }));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(requestedUrl(fetchMock, 1)).toContain('sort=owner&order=desc');
  });

  it('keeps the HOA unset and reports it missing when the response has none', async () => {
    stubFetch({ ...pageBody(1, []), hoa: null });

    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1'),
    });

    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.hoa).toBeNull();
    expect(result.current.hoaMissing).toBe(true);
  });

  it('reports a failed response as a load error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({ ok: false, status: 500 })
    );

    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1'),
    });

    await waitFor(() => expect(result.current.error).not.toBeNull());
    expect(result.current.apartments).toEqual([]);
  });

  it('updates the address with changed query params without a page parameter', async () => {
    stubFetch(pageBody(1, []), pageBody(1, []));
    const { result } = renderHook(() => useHoaApartments('hoa-1'), {
      wrapper: wrapper('/admin/apartments/hoa-1?page=2&search=17'),
    });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => result.current.updateURL({ search: '', activeOnly: 'true' }));
    await waitFor(() => expect(location.current).toBe('?activeOnly=true'));
  });

  it('uses the provided first page without fetching it again', () => {
    const fetchMock = stubFetch();

    const { result } = renderHook(
      () =>
        useHoaApartments('hoa-1', {
          hoa: hoa as never,
          page: {
            items: [apartment('a1') as never],
            page: 1,
            totalPages: 2,
            total: 25,
          },
        }),
      { wrapper: wrapper('/admin/apartments/hoa-1') }
    );

    expect(result.current.loading).toBe(false);
    expect(result.current.apartments).toHaveLength(1);
    expect(result.current.hoa).toEqual(hoa);
    expect(result.current.hoaMissing).toBe(false);
    expect(result.current.hasMore).toBe(true);
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
