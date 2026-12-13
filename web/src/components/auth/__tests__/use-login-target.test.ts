import { renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useLoginTarget } from '@/components/auth/use-login-target';
import { useSearchParams } from '@/platform/router';

vi.mock('@/platform/router', () => ({ useSearchParams: vi.fn() }));

function withParam(value: string | null) {
  vi.mocked(useSearchParams).mockReturnValue({
    get: (key: string) => (key === 'callbackUrl' ? value : null),
  } as never);
}

describe('useLoginTarget', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('opens the requested page after the login', () => {
    withParam('/dashboard/votings/abc');

    const { result } = renderHook(() => useLoginTarget());

    expect(result.current).toEqual({
      requested: '/dashboard/votings/abc',
      target: '/dashboard/votings/abc',
    });
  });

  it('falls back to the dashboard without a request', () => {
    withParam(null);

    const { result } = renderHook(() => useLoginTarget());

    expect(result.current).toEqual({
      requested: null,
      target: '/dashboard',
    });
  });

  it('ignores an address of another site', () => {
    withParam('https://evil.example/dashboard');

    const { result } = renderHook(() => useLoginTarget());

    expect(result.current.target).toBe('/dashboard');
  });
});
