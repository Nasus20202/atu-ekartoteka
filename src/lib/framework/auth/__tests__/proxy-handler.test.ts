import { NextRequest, NextResponse } from 'next/server';
import type { Session } from 'next-auth';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  handleMustChangePassword,
  handleUnauthenticated,
} from '@/lib/framework/auth/proxy-handler';

vi.mock('next/server', async (importOriginal) => {
  const actual = await importOriginal<typeof import('next/server')>();
  return {
    ...actual,
    NextResponse: {
      next: vi.fn(() => ({ type: 'next' })),
      redirect: vi.fn((url: URL) => ({
        type: 'redirect',
        url: url.toString(),
      })),
    },
  };
});

function makeRequest(
  pathname: string,
  mustChangePassword: boolean | undefined
) {
  const url = new URL(`http://localhost${pathname}`);
  return {
    nextUrl: {
      pathname,
      clone: () => new URL(url.toString()),
    },
    auth:
      mustChangePassword !== undefined
        ? { user: { mustChangePassword } }
        : null,
  } as unknown as NextRequest & { auth: Session | null };
}

describe('proxy-handler: handleMustChangePassword', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('returns null when mustChangePassword is false', () => {
    const result = handleMustChangePassword(makeRequest('/dashboard', false));
    expect(result).toBeNull();
    expect(NextResponse.redirect).not.toHaveBeenCalled();
  });

  it('returns null when no session', () => {
    const result = handleMustChangePassword(
      makeRequest('/dashboard', undefined)
    );
    expect(result).toBeNull();
    expect(NextResponse.redirect).not.toHaveBeenCalled();
  });

  it('redirects to /change-password when mustChangePassword is true', () => {
    const result = handleMustChangePassword(makeRequest('/dashboard', true));
    expect(NextResponse.redirect).toHaveBeenCalled();
    const redirectUrl = (NextResponse.redirect as ReturnType<typeof vi.fn>).mock
      .calls[0][0];
    expect(redirectUrl.pathname).toBe('/change-password');
    expect(result).not.toBeNull();
  });

  it('does NOT redirect /change-password even when mustChangePassword is true', () => {
    const result = handleMustChangePassword(
      makeRequest('/change-password', true)
    );
    expect(result).toBeNull();
    expect(NextResponse.redirect).not.toHaveBeenCalled();
  });

  it('does NOT redirect /api/auth routes when mustChangePassword is true', () => {
    const result = handleMustChangePassword(
      makeRequest('/api/auth/session', true)
    );
    expect(result).toBeNull();
  });

  it('does NOT redirect /login when mustChangePassword is true', () => {
    const result = handleMustChangePassword(makeRequest('/login', true));
    expect(result).toBeNull();
  });

  it.each(['/privacy', '/privacy/'])(
    'does NOT redirect %s when mustChangePassword is true',
    (pathname) => {
      const result = handleMustChangePassword(makeRequest(pathname, true));
      expect(result).toBeNull();
      expect(NextResponse.redirect).not.toHaveBeenCalled();
    }
  );

  it.each(['/privacy-anything', '/privacyx/policy'])(
    'still redirects %s when mustChangePassword is true',
    (pathname) => {
      handleMustChangePassword(makeRequest(pathname, true));
      expect(NextResponse.redirect).toHaveBeenCalled();
    }
  );

  it.each(['/login-help', '/logout-anyway', '/api/authx/session'])(
    'does not treat %s as an allowlisted prefix',
    (pathname) => {
      const result = handleMustChangePassword(makeRequest(pathname, true));

      expect(result).not.toBeNull();
      expect(NextResponse.redirect).toHaveBeenCalled();
    }
  );

  it('does allow a nested path under an allowlisted prefix', () => {
    const result = handleMustChangePassword(
      makeRequest('/api/auth/callback/google', true)
    );

    expect(result).toBeNull();
  });

  it('does not redirect a nested allowlisted path to /dashboard', () => {
    const result = handleMustChangePassword(
      makeRequest('/change-password-old', false)
    );

    expect(result).toBeNull();
  });

  it('redirects /change-password to /dashboard when mustChangePassword is false', () => {
    const result = handleMustChangePassword(
      makeRequest('/change-password', false)
    );
    expect(NextResponse.redirect).toHaveBeenCalled();
    const redirectUrl = (NextResponse.redirect as ReturnType<typeof vi.fn>).mock
      .calls[0][0];
    expect(redirectUrl.pathname).toBe('/dashboard');
    expect(result).not.toBeNull();
  });

  it('does NOT redirect /change-password when no session', () => {
    const result = handleMustChangePassword(
      makeRequest('/change-password', undefined)
    );
    expect(result).toBeNull();
    expect(NextResponse.redirect).not.toHaveBeenCalled();
  });

  it('redirects /admin routes when mustChangePassword is true', () => {
    const result = handleMustChangePassword(makeRequest('/admin/users', true));
    expect(result).not.toBeNull();
    expect(NextResponse.redirect).toHaveBeenCalled();
  });
});

function makeAnonymousRequest(pathname: string, search = '', method = 'GET') {
  const url = new URL(`http://localhost${pathname}${search}`);
  return {
    method,
    nextUrl: {
      pathname,
      search,
      clone: () => new URL(url.toString()),
    },
    auth: null,
  } as unknown as NextRequest & { auth: Session | null };
}

describe('proxy-handler: handleUnauthenticated', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('sends an anonymous visitor to the login with the requested path', () => {
    handleUnauthenticated(
      makeAnonymousRequest('/dashboard/votings/abc', '?tab=1')
    );

    const url = (NextResponse.redirect as ReturnType<typeof vi.fn>).mock
      .calls[0][0] as URL;
    expect(url.pathname).toBe('/login');
    expect(url.searchParams.get('callbackUrl')).toBe(
      '/dashboard/votings/abc?tab=1'
    );
    expect(url.searchParams.size).toBe(1);
  });

  it('protects the admin pages as well', () => {
    expect(
      handleUnauthenticated(makeAnonymousRequest('/admin/users'))
    ).not.toBe(null);
  });

  it.each(['/', '/login', '/privacy', '/register', '/api/health'])(
    'leaves the public path %s alone',
    (pathname) => {
      expect(handleUnauthenticated(makeAnonymousRequest(pathname))).toBeNull();
    }
  );

  it('leaves a Server Action post to answer with its own denial', () => {
    const result = handleUnauthenticated(
      makeAnonymousRequest('/dashboard', '', 'POST')
    );

    expect(result).toBeNull();
  });

  it('lets a signed-in user through', () => {
    const request = {
      ...makeAnonymousRequest('/dashboard'),
      auth: { user: { mustChangePassword: false } },
    } as unknown as NextRequest & { auth: Session | null };

    expect(handleUnauthenticated(request)).toBeNull();
  });
});
