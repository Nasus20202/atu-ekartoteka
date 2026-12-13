import { describe, expect, it } from 'vitest';

import { isLocalPath, toLocalPath } from '@/lib/shared/local-path';

describe('local paths', () => {
  it.each(['/', '/dashboard', '/admin/users?q=a%20b', '/a#b', '/a/b/../c'])(
    'accepts %s',
    (value) => {
      expect(isLocalPath(value)).toBe(true);
      expect(toLocalPath(value)).toBe(value);
    }
  );

  it.each([
    '//evil.example',
    '//evil.example/phish',
    '/\\evil.example',
    '\\\\evil.example',
    'https://evil.example',
    'javascript:alert(1)',
    'mailto:a@b.pl',
    'evil.example',
    'dashboard',
    '',
    '/a\nb',
    '/a\tb',
    '/a\\b',
  ])('refuses %j', (value) => {
    expect(isLocalPath(value)).toBe(false);
    expect(toLocalPath(value)).toBe('/');
  });
});
