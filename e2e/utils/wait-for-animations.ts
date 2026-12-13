import type { Page } from '@playwright/test';

/**
 * Waits until every finite animation on the page has ended, so a measurement
 * or a click at measured coordinates is not taken mid-transition.
 */
export async function waitForAnimations(page: Page) {
  await page.evaluate(() =>
    Promise.allSettled(
      document
        .getAnimations()
        .filter(
          (animation) =>
            animation.effect?.getComputedTiming().endTime !== Infinity
        )
        .map((animation) => animation.finished)
    )
  );
}
