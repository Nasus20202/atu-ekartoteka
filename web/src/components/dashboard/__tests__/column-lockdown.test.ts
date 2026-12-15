import { describe, expect, it } from 'vitest';

import { getColumnStickyTop } from '@/components/dashboard/column-lockdown';

const VIEWPORT = 1000;
// Under the 64px navbar plus a 16px gap
const NAVBAR_OFFSET = 80;
const BOTTOM_GAP = 16;

describe('getColumnStickyTop', () => {
  it('pins a column that fits the viewport below the navbar', () => {
    expect(getColumnStickyTop(500, VIEWPORT)).toBe(NAVBAR_OFFSET);
  });

  it('pins a column that exactly fits below the navbar', () => {
    const fits = VIEWPORT - NAVBAR_OFFSET - BOTTOM_GAP;
    expect(getColumnStickyTop(fits, VIEWPORT)).toBe(NAVBAR_OFFSET);
  });

  it('gives a taller column a negative top so it locks at its bottom', () => {
    expect(getColumnStickyTop(1500, VIEWPORT)).toBe(
      VIEWPORT - 1500 - BOTTOM_GAP
    );
  });
});
