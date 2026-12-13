import { describe, expect, it } from 'vitest';

import { homePathFor } from '@/lib/auth/rules/home-path';

describe('homePathFor', () => {
  it('opens the admin area for an admin and the dashboard for anyone else', () => {
    expect(homePathFor({ role: 'ADMIN' })).toBe('/admin/apartments');
    expect(homePathFor({ role: 'TENANT' })).toBe('/dashboard');
    expect(homePathFor(null)).toBe('/dashboard');
    expect(homePathFor(undefined)).toBe('/dashboard');
  });
});
