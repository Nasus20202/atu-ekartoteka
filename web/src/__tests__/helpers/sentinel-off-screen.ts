import { afterEach, beforeEach, vi } from 'vitest';

const SENTINEL_TEST_ID = 'infinite-scroll-sentinel';
const BELOW_THE_FOLD_PX = 10000;

/**
 * The test setup lays every element out at the top of the viewport, where the
 * infinite scroll sentinel would load the next page by itself. Tests that load
 * pages with the manual button call this to keep the sentinel out of view.
 */
export function keepSentinelOffScreen() {
  beforeEach(() => {
    const layout = HTMLElement.prototype.getBoundingClientRect;
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(
      function (this: HTMLElement) {
        if (this.dataset.testid !== SENTINEL_TEST_ID) return layout.call(this);
        return DOMRect.fromRect({
          x: 0,
          y: BELOW_THE_FOLD_PX,
          width: 1,
          height: 1,
        });
      }
    );
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });
}
