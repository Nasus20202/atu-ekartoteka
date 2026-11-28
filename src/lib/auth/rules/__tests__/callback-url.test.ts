import { describe, expect, it } from 'vitest';

import {
  isProtectedPath,
  loginPathFor,
  safeCallbackPath,
} from '@/lib/auth/rules/callback-url';

describe('safeCallbackPath', () => {
  it.each([
    ['/dashboard/votings/abc', '/dashboard/votings/abc'],
    ['/admin/votings?status=ACTIVE', '/admin/votings?status=ACTIVE'],
    ['/dashboard#section', '/dashboard'],
  ])('keeps the path of this app %s', (value, expected) => {
    expect(safeCallbackPath(value)).toBe(expected);
  });

  it.each([
    null,
    undefined,
    '',
    'dashboard',
    'https://evil.example/dashboard',
    '//evil.example',
    '/\\evil.example',
    '/dashboard\n/x',
    'javascript:alert(1)',
  ])('rejects %s', (value) => {
    expect(safeCallbackPath(value)).toBeNull();
  });

  it.each(['/login', '/login?callbackUrl=%2Fdashboard', '/api/auth/signout'])(
    'rejects %s, which would only lead back to the login',
    (value) => {
      expect(safeCallbackPath(value)).toBeNull();
    }
  );
});

describe('isProtectedPath', () => {
  it.each(['/dashboard', '/dashboard/votings', '/admin', '/admin/users'])(
    'protects %s',
    (path) => {
      expect(isProtectedPath(path)).toBe(true);
    }
  );

  it.each(['/', '/login', '/privacy', '/dashboardx', '/administrator'])(
    'leaves %s public',
    (path) => {
      expect(isProtectedPath(path)).toBe(false);
    }
  );
});

describe('loginPathFor', () => {
  it('encodes the path and its query', () => {
    expect(loginPathFor('/dashboard/votings?a=1&b=2')).toBe(
      '/login?callbackUrl=%2Fdashboard%2Fvotings%3Fa%3D1%26b%3D2'
    );
  });
});
