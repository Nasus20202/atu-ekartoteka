import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { useHeaderStuck } from '@/components/layout/use-header-stuck';

type ObserverCallback = (entries: Partial<IntersectionObserverEntry>[]) => void;

const SENTINEL_TOP_AT_REST = 200;
const SENTINEL_TOP_SCROLLED = -20;
const UNDER_NAVBAR_ENTRY = {
  isIntersecting: false,
  boundingClientRect: { top: SENTINEL_TOP_SCROLLED } as DOMRectReadOnly,
};

let callback: ObserverCallback;
const disconnect = vi.fn();

function createSentinel() {
  const sentinel = document.createElement('div');
  let top = SENTINEL_TOP_AT_REST;
  Object.defineProperty(sentinel, 'getBoundingClientRect', {
    configurable: true,
    value: () => ({ top }) as unknown as DOMRect,
  });
  return {
    sentinel,
    setTop: (value: number) => {
      top = value;
    },
  };
}

function renderWithSentinel() {
  const { sentinel, setTop } = createSentinel();
  const view = renderHook(() => {
    const value = useHeaderStuck();
    value.sentinelRef.current = sentinel;
    return value;
  });
  return { ...view, setTop };
}

describe('useHeaderStuck', () => {
  beforeEach(() => {
    disconnect.mockClear();
    vi.stubGlobal(
      'IntersectionObserver',
      class {
        constructor(cb: ObserverCallback) {
          callback = cb;
        }
        observe = vi.fn();
        disconnect = disconnect;
      }
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('is not stuck at rest', () => {
    const { result } = renderWithSentinel();

    expect(result.current.isStuck).toBe(false);
  });

  it('becomes stuck once the sentinel scrolls under the navbar', () => {
    const { result, setTop } = renderWithSentinel();

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => callback([UNDER_NAVBAR_ENTRY]));

    expect(result.current.isStuck).toBe(true);
  });

  it('is released when the sentinel returns into view', () => {
    const { result, setTop } = renderWithSentinel();

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => callback([UNDER_NAVBAR_ENTRY]));
    setTop(SENTINEL_TOP_AT_REST);
    act(() =>
      callback([
        {
          isIntersecting: true,
          boundingClientRect: { top: SENTINEL_TOP_AT_REST } as DOMRectReadOnly,
        },
      ])
    );

    expect(result.current.isStuck).toBe(false);
  });

  it('ignores a stale observer entry that arrives after scrolling back', () => {
    const { result, setTop } = renderWithSentinel();

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });
    setTop(SENTINEL_TOP_AT_REST);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });
    act(() => callback([UNDER_NAVBAR_ENTRY]));

    expect(result.current.isStuck).toBe(false);
  });

  it('follows the sentinel on scroll, without waiting for the observer', () => {
    const { sentinel, setTop } = createSentinel();
    const { result } = renderHook(() => {
      const value = useHeaderStuck();
      value.sentinelRef.current = sentinel;
      return value;
    });

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });
    expect(result.current.isStuck).toBe(true);

    setTop(SENTINEL_TOP_AT_REST);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });
    expect(result.current.isStuck).toBe(false);
  });

  it('disconnects the observer and listeners on unmount', () => {
    const removeEventListener = vi.spyOn(window, 'removeEventListener');
    const { unmount } = renderWithSentinel();

    unmount();

    expect(disconnect).toHaveBeenCalled();
    expect(removeEventListener).toHaveBeenCalledWith(
      'scroll',
      expect.any(Function)
    );
    removeEventListener.mockRestore();
  });

  it('stays not stuck without IntersectionObserver support', () => {
    vi.unstubAllGlobals();
    vi.stubGlobal('IntersectionObserver', undefined);

    const { result } = renderWithSentinel();

    expect(result.current.isStuck).toBe(false);
  });

  it('measures the resting height when the header becomes stuck', () => {
    const content = document.createElement('div');
    let height = 96;
    Object.defineProperty(content, 'offsetHeight', { get: () => height });

    const { sentinel, setTop } = createSentinel();
    const { result } = renderHook(() => {
      const value = useHeaderStuck();
      value.sentinelRef.current = sentinel;
      value.contentRef.current = content;
      return value;
    });
    expect(result.current.restingHeight).toBeUndefined();

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => callback([UNDER_NAVBAR_ENTRY]));
    expect(result.current.restingHeight).toBe(96);

    // The bar is compacted now, so a later measurement must not replace it
    height = 56;
    act(() => callback([UNDER_NAVBAR_ENTRY]));

    expect(result.current.restingHeight).toBe(96);
  });

  it('measures the resting height again on the next scroll under the navbar', () => {
    const content = document.createElement('div');
    let height = 96;
    Object.defineProperty(content, 'offsetHeight', { get: () => height });

    const { sentinel, setTop } = createSentinel();
    const { result } = renderHook(() => {
      const value = useHeaderStuck();
      value.sentinelRef.current = sentinel;
      value.contentRef.current = content;
      return value;
    });

    setTop(SENTINEL_TOP_SCROLLED);
    act(() => callback([UNDER_NAVBAR_ENTRY]));
    setTop(SENTINEL_TOP_AT_REST);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });

    // The content actually got taller after a font swap or a resize
    height = 120;
    setTop(SENTINEL_TOP_SCROLLED);
    act(() => callback([UNDER_NAVBAR_ENTRY]));

    expect(result.current.restingHeight).toBe(120);
  });
});
