import { describe, expect, it } from 'vitest';

import {
  COLUMN_BOTTOM_GAP_PX,
  COLUMN_TOP_OFFSET_PX,
  getColumnStickyTop,
} from '@/components/dashboard/column-lockdown';

const VIEWPORT = 1000;

describe('getColumnStickyTop', () => {
  it('pins a column that fits the viewport below the navbar', () => {
    expect(getColumnStickyTop(500, VIEWPORT)).toBe(COLUMN_TOP_OFFSET_PX);
  });

  it('pins a column that exactly fits below the navbar', () => {
    const fits = VIEWPORT - COLUMN_TOP_OFFSET_PX - COLUMN_BOTTOM_GAP_PX;
    expect(getColumnStickyTop(fits, VIEWPORT)).toBe(COLUMN_TOP_OFFSET_PX);
  });

  it('gives a taller column a negative top so it locks at its bottom', () => {
    expect(getColumnStickyTop(1500, VIEWPORT)).toBe(
      VIEWPORT - 1500 - COLUMN_BOTTOM_GAP_PX
    );
  });
});
