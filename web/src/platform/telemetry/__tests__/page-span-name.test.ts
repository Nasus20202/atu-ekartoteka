import { describe, expect, it } from 'vitest';

import { pageSpanName } from '@/platform/telemetry/page-span-name';

describe('pageSpanName', () => {
  it('names the page after its route path', () => {
    expect(pageSpanName('/dashboard/charges/$year')).toBe(
      'page /dashboard/charges/$year'
    );
  });

  it('drops the trailing slash of an index route', () => {
    expect(pageSpanName('/dashboard/')).toBe('page /dashboard');
    expect(pageSpanName('/')).toBe('page /');
  });

  it('falls back to a bare name for paths the server would refuse', () => {
    expect(pageSpanName(undefined)).toBe('page');
    expect(pageSpanName('')).toBe('page');
    expect(pageSpanName('/a b')).toBe('page');
  });
});
