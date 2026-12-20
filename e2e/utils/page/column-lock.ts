import { expect, type Locator, type Page } from '@playwright/test';

// The bottom gap of the lock (web/src/components/dashboard/column-lockdown.ts)
const BOTTOM_GAP_PX = 16;
const TOLERANCE_PX = 2;
const WHEEL_STEP_PX = 250;
const MAX_WHEEL_STEPS = 30;

function bottomOf(column: Locator) {
  return column.evaluate((el) => el.getBoundingClientRect().bottom);
}

/**
 * Wheels the page down until the locked column's bottom reaches the bottom of
 * the viewport, then wheels further and expects it to stay there while the
 * other column keeps moving.
 */
export async function expectColumnBottomLock(
  page: Page,
  locked: Locator,
  moving: Locator
) {
  const viewport = page.viewportSize();
  expect(viewport).not.toBeNull();
  const lockBottom = (viewport?.height ?? 0) - BOTTOM_GAP_PX;
  const distanceFromLock = async () =>
    Math.abs((await bottomOf(locked)) - lockBottom);

  await page.mouse.move(
    (viewport?.width ?? 0) / 2,
    (viewport?.height ?? 0) / 2
  );
  // Before the lock the column scrolls with the page, so its bottom rises
  await expect(async () => {
    await page.mouse.wheel(0, WHEEL_STEP_PX);
    expect(await distanceFromLock()).toBeLessThan(TOLERANCE_PX);
  }).toPass({ intervals: [100], timeout: MAX_WHEEL_STEPS * 200 });

  const movingBefore = await bottomOf(moving);
  await page.mouse.wheel(0, WHEEL_STEP_PX);
  await expect.poll(() => bottomOf(moving)).toBeLessThan(movingBefore);
  expect(await distanceFromLock()).toBeLessThan(TOLERANCE_PX);
}
