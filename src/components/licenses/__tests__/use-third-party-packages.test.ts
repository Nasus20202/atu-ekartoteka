import { renderHook, waitFor } from '@testing-library/react';
import { createElement, type ReactNode } from 'react';
import { SWRConfig } from 'swr';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { useThirdPartyPackages } from '@/components/licenses/use-third-party-packages';
import { THIRD_PARTY_PACKAGES_URL } from '@/lib/licenses/rules/third-party-packages-url';

const PACKAGES = [
  {
    name: 'react',
    version: '19.3.1',
    license: 'MIT',
    author: null,
    homepage: null,
  },
];

// A fresh cache per test, so one test's response is not served to the next
function wrapper({ children }: { children: ReactNode }) {
  return createElement(
    SWRConfig,
    { value: { provider: () => new Map(), dedupingInterval: 0 } },
    children
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('useThirdPartyPackages', () => {
  it('loads the generated package list', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        new Response(JSON.stringify(PACKAGES), { status: 200 })
      );
    vi.stubGlobal('fetch', fetchMock);

    const { result } = renderHook(() => useThirdPartyPackages(), { wrapper });

    expect(result.current.loading).toBe(true);
    await waitFor(() => expect(result.current.packages).toEqual(PACKAGES));
    expect(result.current.failed).toBe(false);
    expect(fetchMock).toHaveBeenCalledWith(THIRD_PARTY_PACKAGES_URL);
  });

  it('reports a failed request instead of retrying it', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('', { status: 404 }))
    );

    const { result } = renderHook(() => useThirdPartyPackages(), { wrapper });

    await waitFor(() => expect(result.current.failed).toBe(true));
    expect(result.current.packages).toBeUndefined();
    expect(result.current.loading).toBe(false);
  });
});
