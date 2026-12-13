import { expect, type Locator } from '@playwright/test';

const CHECKED_TIMEOUT_MS = 2000;

/**
 * Clicks the checkbox itself until it reports checked. Clicking the wrapping
 * label instead can toggle twice in Firefox (the label's activation click
 * plus the physical hit on the control), leaving the box unchecked after
 * every attempt. The click is repeated only while the box is still
 * unchecked, so a retry does not toggle it back off.
 */
export async function clickToCheck(_option: Locator, checkbox: Locator) {
  await expect(async () => {
    if (!(await checkbox.isChecked())) await checkbox.click();
    await expect(checkbox).toBeChecked({ timeout: CHECKED_TIMEOUT_MS });
  }).toPass();
}
