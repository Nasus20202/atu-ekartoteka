import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getColumnStickyTop } from '@/components/dashboard/column-lockdown';
import { useColumnLockdown } from '@/components/dashboard/use-column-lockdown';

const VIEWPORT_HEIGHT = 1000;

function Harness() {
  const { mainRef, asideRef } = useColumnLockdown();
  return (
    <div>
      <aside ref={asideRef} data-testid="aside">
        <p>Powiadomienia</p>
      </aside>
      <div ref={mainRef} data-testid="main">
        <p>Mieszkania</p>
      </div>
    </div>
  );
}

let originalMatchMedia: typeof window.matchMedia;
let originalInnerHeight: number;
let heights: { main: number; aside: number };

function mockDesktop(matches: boolean) {
  window.matchMedia = vi.fn((query: string) => ({
    matches,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia;
}

beforeEach(() => {
  originalMatchMedia = window.matchMedia;
  originalInnerHeight = window.innerHeight;
  Object.defineProperty(window, 'innerHeight', {
    configurable: true,
    value: VIEWPORT_HEIGHT,
  });
  heights = { main: 1500, aside: 500 };
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(
    function (this: HTMLElement) {
      const id = this.dataset.testid;
      return id === 'main' || id === 'aside' ? heights[id] : 0;
    }
  );
});

afterEach(() => {
  window.matchMedia = originalMatchMedia;
  Object.defineProperty(window, 'innerHeight', {
    configurable: true,
    value: originalInnerHeight,
  });
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('useColumnLockdown', () => {
  it('makes both columns sticky with a top derived from their heights', () => {
    mockDesktop(true);
    render(<Harness />);

    const main = screen.getByTestId('main');
    const aside = screen.getByTestId('aside');
    expect(main.style.position).toBe('sticky');
    expect(main.style.top).toBe(
      `${getColumnStickyTop(heights.main, VIEWPORT_HEIGHT)}px`
    );
    expect(aside.style.position).toBe('sticky');
    expect(aside.style.top).toBe(
      `${getColumnStickyTop(heights.aside, VIEWPORT_HEIGHT)}px`
    );
  });

  it('recomputes the top when the viewport resizes', () => {
    mockDesktop(true);
    render(<Harness />);
    Object.defineProperty(window, 'innerHeight', {
      configurable: true,
      value: 2000,
    });

    fireEvent(window, new Event('resize'));

    expect(screen.getByTestId('main').style.top).toBe(
      `${getColumnStickyTop(heights.main, 2000)}px`
    );
  });

  it('recomputes the top when a column resizes', () => {
    let notifyResize: () => void = () => {};
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(callback: () => void) {
          notifyResize = callback;
        }

        observe() {}

        disconnect() {}
      }
    );
    mockDesktop(true);
    render(<Harness />);
    heights.aside = 1200;

    notifyResize();

    expect(screen.getByTestId('aside').style.top).toBe(
      `${getColumnStickyTop(heights.aside, VIEWPORT_HEIGHT)}px`
    );
  });

  it('leaves the columns static below the desktop breakpoint', () => {
    mockDesktop(false);
    render(<Harness />);

    expect(screen.getByTestId('main').style.position).toBe('');
    expect(screen.getByTestId('aside').style.position).toBe('');
  });

  it('clears the sticky styles on unmount', () => {
    mockDesktop(true);
    const { unmount } = render(<Harness />);
    const main = screen.getByTestId('main');

    unmount();

    expect(main.style.position).toBe('');
    expect(main.style.top).toBe('');
  });
});
