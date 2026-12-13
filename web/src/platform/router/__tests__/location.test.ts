import { describe, expect, it } from 'vitest';

import {
  parseSearchParams,
  stringifySearchParams,
  toLocation,
} from '@/platform/router/location';

describe('parseSearchParams', () => {
  it('reads a text per name and a list for a repeated name', () => {
    expect(parseSearchParams('?q=abc&tag=a&tag=b')).toEqual({
      q: 'abc',
      tag: ['a', 'b'],
    });
  });
});

describe('stringifySearchParams', () => {
  it('writes texts and lists, and leaves out empty values', () => {
    expect(
      stringifySearchParams({ q: 'a b', tag: ['x', 'y'], skip: undefined })
    ).toBe('?q=a+b&tag=x&tag=y');
    expect(stringifySearchParams({})).toBe('');
  });
});

describe('toLocation', () => {
  it('splits a path into its path, query and hash', () => {
    expect(toLocation('/items/7?q=x&q2=y#top')).toEqual({
      to: '/items/7',
      search: { q: 'x', q2: 'y' },
      hash: 'top',
    });
  });

  it('keeps a plain path without a query or hash', () => {
    expect(toLocation('/privacy')).toEqual({
      to: '/privacy',
      search: {},
      hash: undefined,
    });
  });

  it('opens the home page for a target that is not a path of this app', () => {
    expect(toLocation('https://evil.example/phish')).toEqual({
      to: '/',
      search: {},
      hash: undefined,
    });
  });

  it('keeps the home path for a hash-only target', () => {
    expect(toLocation('/#')).toEqual({
      to: '/',
      search: {},
      hash: undefined,
    });
  });
});
