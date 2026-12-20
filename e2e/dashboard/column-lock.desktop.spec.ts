/**
 * Dashboard column lock: on desktop the shorter column locks while the taller
 * one keeps scrolling, whichever of the two is shorter. The phone projects
 * skip this file (*.desktop.spec.ts): they emulate touch, without a wheel.
 */

import type { Locator, Page } from '@playwright/test';

import { expect, test } from '../fixtures';
import { expectColumnBottomLock } from '../utils/page/column-lock';
import { expandNotifications } from '../utils/page/expand-notifications';

const DESKTOP_VIEWPORT = { width: 1440, height: 900 };
// The navbar offset of the lock (web/src/components/dashboard/column-lockdown.ts)
const TOP_OFFSET_PX = 80;
// Heights forced on the columns, so the layout does not depend on the seed
const TALL_PX = DESKTOP_VIEWPORT.height * 3;
const SHORTER_PX = DESKTOP_VIEWPORT.height * 1.5;
const FITS_PX = 300;
const TOLERANCE_PX = 2;

function columns(page: Page): Record<'main' | 'aside', Locator> {
  const row = page.locator('main aside').locator('..');
  return {
    aside: row.locator(':scope > aside'),
    main: row.locator(':scope > div'),
  };
}

/** Pads a column to a height with a spacer, like a section streaming in. */
async function setColumnHeight(column: Locator, heightPx: number) {
  await column.evaluate((el: HTMLElement, height) => {
    el.querySelector('[data-e2e-spacer]')?.remove();
    const spacer = document.createElement('div');
    spacer.setAttribute('data-e2e-spacer', '');
    spacer.style.height = `${Math.max(0, height - el.offsetHeight)}px`;
    el.append(spacer);
  }, heightPx);
}

async function openDashboard(page: Page, viewport: typeof DESKTOP_VIEWPORT) {
  await page.setViewportSize(viewport);
  await page.goto('/dashboard');
  await expandNotifications(page);
  await expect(columns(page).aside).toBeVisible();
}

test.describe('Dashboard column lock on desktop', () => {
  test('locks the shorter main column at its bottom while the notifications scroll', async ({
    userPage,
  }) => {
    await openDashboard(userPage, DESKTOP_VIEWPORT);
    const cols = columns(userPage);
    await setColumnHeight(cols.aside, TALL_PX);
    await setColumnHeight(cols.main, SHORTER_PX);

    await expectColumnBottomLock(userPage, cols.main, cols.aside);
  });

  test('locks the shorter notifications column at its bottom while the main column scrolls', async ({
    userPage,
  }) => {
    await openDashboard(userPage, DESKTOP_VIEWPORT);
    const cols = columns(userPage);
    await setColumnHeight(cols.main, TALL_PX);
    await setColumnHeight(cols.aside, SHORTER_PX);

    await expectColumnBottomLock(userPage, cols.aside, cols.main);
  });

  test('pins a shorter column that fits the viewport below the navbar', async ({
    userPage,
  }) => {
    await openDashboard(userPage, DESKTOP_VIEWPORT);
    const cols = columns(userPage);
    await setColumnHeight(cols.main, TALL_PX);
    await cols.aside.evaluate((el: HTMLElement, height) => {
      el.style.maxHeight = `${height}px`;
      el.style.overflow = 'hidden';
    }, FITS_PX);

    await userPage.mouse.move(
      DESKTOP_VIEWPORT.width / 2,
      DESKTOP_VIEWPORT.height / 2
    );
    await userPage.mouse.wheel(0, DESKTOP_VIEWPORT.height);

    await expect
      .poll(() =>
        cols.aside.evaluate(
          (el, top) => Math.abs(el.getBoundingClientRect().top - top),
          TOP_OFFSET_PX
        )
      )
      .toBeLessThan(TOLERANCE_PX);
    await expect
      .poll(() => cols.main.evaluate((el) => el.getBoundingClientRect().top))
      .toBeLessThan(0);
  });
});
