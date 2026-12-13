import { renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { useAwaitingVotings } from '@/components/navigation/use-awaiting-votings';

const render = (enabled: boolean) =>
  renderHook(() => useAwaitingVotings(enabled), {});

describe('useAwaitingVotings', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('reads the count once it is enabled', async () => {
    const fetch = vi.fn(async () => Response.json({ count: 3 }));
    vi.stubGlobal('fetch', fetch);

    const { result } = render(true);

    expect(result.current).toEqual({ count: undefined, settled: false });
    await waitFor(() =>
      expect(result.current).toEqual({ count: 3, settled: true })
    );
    expect(fetch).toHaveBeenCalledOnce();
    expect(String(fetch.mock.calls[0]?.at(0))).toBe('/api/votings/awaiting');
  });

  it('asks nothing and is settled when disabled', () => {
    const fetch = vi.fn();
    vi.stubGlobal('fetch', fetch);

    const { result } = render(false);

    expect(result.current).toEqual({ count: undefined, settled: true });
    expect(fetch).not.toHaveBeenCalled();
  });

  it('settles without a count when the read fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(null, { status: 500 }))
    );

    const { result } = render(true);

    await waitFor(() => expect(result.current.settled).toBe(true));
    expect(result.current.count).toBeUndefined();
  });
});
