// A column that fits the viewport pins this far below its top edge:
// under the 64px navbar plus a 16px gap, matching the earlier lg:top-20.
export const COLUMN_TOP_OFFSET_PX = 80;
// A column taller than the viewport rests this far above its bottom edge.
export const COLUMN_BOTTOM_GAP_PX = 16;

/**
 * The sticky `top` of a dashboard column. A column that fits between the
 * navbar offset and the bottom gap pins below the navbar; a taller one gets a
 * negative top, so it scrolls naturally until its bottom reaches the bottom
 * of the viewport and the browser holds it there until the row ends.
 */
export function getColumnStickyTop(
  columnHeightPx: number,
  viewportHeightPx: number
): number {
  return Math.min(
    COLUMN_TOP_OFFSET_PX,
    viewportHeightPx - columnHeightPx - COLUMN_BOTTOM_GAP_PX
  );
}
