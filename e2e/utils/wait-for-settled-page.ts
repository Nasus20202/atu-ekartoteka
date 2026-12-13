import type { Page } from '@playwright/test';

const SETTLE_TIMEOUT_MS = 10_000;

/** The element the SPA mounts on with createRoot (web/index.html). */
export const APP_ROOT_SELECTOR = '#root';
/** Property React sets on the element passed to createRoot. */
export const REACT_ROOT_KEY_PREFIX = '__reactContainer';
/**
 * The shared Skeleton primitive (src/components/ui/skeleton.tsx): every
 * Suspense fallback and loading state of a page is built from it.
 */
export const SKELETON_SELECTOR = '[aria-hidden="true"][class*="animate-pulse"]';
/**
 * Set by the SPA while it does not know yet what the address shows: the
 * session or the account of a guarded page is still loading, or the visitor is
 * about to be redirected (web/src/platform/app/app-busy.tsx). Nothing is
 * visible then, so "no skeleton" alone would look settled too early.
 */
export const APP_BUSY_SELECTOR = '[data-app-busy]';

/**
 * What a test could rely on after goto() in the server-rendered app: the
 * document had streamed in full, so every section showed its data instead of
 * its skeleton, and React had taken over the page. The SPA renders the same
 * sections in the browser, so this waits for React to mount on the root
 * element, for the guards and redirects to finish and for every visible
 * skeleton to be replaced.
 *
 * Pages without the app root (the mock inbox, files) are settled at load.
 * Like the old wait, a page that does not settle in time is left to the
 * test's own assertions instead of failing here.
 */
export async function waitForSettledPage(page: Page): Promise<void> {
  await page
    .waitForFunction(
      ({ rootSelector, rootKeyPrefix, skeletonSelector, busySelector }) => {
        const root = document.querySelector(rootSelector);
        if (!root) return true;

        const mounted =
          Object.keys(root).some((key) => key.startsWith(rootKeyPrefix)) &&
          root.childElementCount > 0;
        const loading = Array.from(
          document.querySelectorAll(skeletonSelector)
        ).some((element) => element.getClientRects().length > 0);

        const busy = document.querySelector(busySelector) !== null;

        return mounted && !busy && !loading;
      },
      {
        rootSelector: APP_ROOT_SELECTOR,
        rootKeyPrefix: REACT_ROOT_KEY_PREFIX,
        skeletonSelector: SKELETON_SELECTOR,
        busySelector: APP_BUSY_SELECTOR,
      },
      { timeout: SETTLE_TIMEOUT_MS }
    )
    .catch(() => undefined);
}
