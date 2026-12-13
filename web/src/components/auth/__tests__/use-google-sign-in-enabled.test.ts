import { renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { useGoogleSignInEnabled } from '@/components/auth/use-google-sign-in-enabled';

describe('useGoogleSignInEnabled', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('reports null until the config has loaded', () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => {}))
    );

    const { result } = renderHook(() => useGoogleSignInEnabled(), {});

    expect(result.current).toBeNull();
  });

  it('reports true when Google sign-in is configured', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ enabled: true }),
      })
    );

    const { result } = renderHook(() => useGoogleSignInEnabled(), {});

    await waitFor(() => expect(result.current).toBe(true));
    expect(fetch).toHaveBeenCalledWith('/api/config/google');
  });

  it('reports false when Google sign-in is disabled', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ enabled: false }),
      })
    );

    const { result } = renderHook(() => useGoogleSignInEnabled(), {});

    await waitFor(() => expect(result.current).toBe(false));
  });

  it('reports false when the config request fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockRejectedValue(new Error('Network error'))
    );

    const { result } = renderHook(() => useGoogleSignInEnabled(), {});

    await waitFor(() => expect(result.current).toBe(false));
  });
});
