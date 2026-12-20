import { expect, type Locator } from '@playwright/test';

const ATTEMPT_TIMEOUT_MS = 8000;

type Outcome = 'visible' | 'hidden';

/**
 * A click that lands while React re-renders the control is dropped, and the
 * page then never reaches the state the test waits for. The click is repeated
 * until `result` is in the expected state, and skipped once it already is, so
 * a click that did work is never followed by a second one.
 */
export async function clickUntil(
  target: Locator,
  result: Locator,
  outcome: Outcome = 'visible'
) {
  await expect(async () => {
    const reached = (await result.isVisible()) === (outcome === 'visible');
    if (!reached) await target.click({ timeout: ATTEMPT_TIMEOUT_MS });

    if (outcome === 'visible') {
      await expect(result).toBeVisible({ timeout: ATTEMPT_TIMEOUT_MS });
    } else {
      await expect(result).toBeHidden({ timeout: ATTEMPT_TIMEOUT_MS });
    }
  }).toPass();
}
