import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useLogout } from '@/components/account/use-logout';

const mockSignOut = vi.fn();
const mockReplace = vi.fn();

vi.mock('@/platform/session', () => ({
  signOut: (...args: unknown[]) => mockSignOut(...args),
}));

vi.mock('@/platform/router', () => ({
  useRouter: () => ({ replace: mockReplace }),
}));

describe('useLogout', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockSignOut.mockResolvedValue(undefined);
  });

  it('signs out and navigates once to the login page', async () => {
    const { result } = renderHook(() => useLogout());

    await act(() => result.current.logout());

    expect(mockSignOut).toHaveBeenCalledExactlyOnceWith();
    expect(mockReplace).toHaveBeenCalledExactlyOnceWith('/login');
    expect(result.current.pending).toBe(false);
  });

  it('does not navigate when sign out fails and clears the pending state', async () => {
    mockSignOut.mockRejectedValueOnce(new Error('network'));
    const { result } = renderHook(() => useLogout());

    await act(async () => {
      await expect(result.current.logout()).rejects.toThrow('network');
    });

    expect(mockReplace).not.toHaveBeenCalled();
    expect(result.current.pending).toBe(false);
  });
});
