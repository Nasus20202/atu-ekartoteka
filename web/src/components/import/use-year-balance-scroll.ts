import { useCallback, useEffect, useRef, useState } from 'react';

const EDGE_TOLERANCE_PX = 2;
export const YEAR_START_ATTRIBUTE = 'data-year-start';

type Direction = 'previous' | 'next';

/**
 * Scrolls a wide year table one year at a time, keeping its first column in
 * view. The table starts scrolled to the right, on the newest year.
 */
export function useYearBalanceScroll() {
  const ref = useRef<HTMLDivElement>(null);
  const [atStart, setAtStart] = useState(true);
  const [atEnd, setAtEnd] = useState(true);

  const update = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    setAtStart(el.scrollLeft <= EDGE_TOLERANCE_PX);
    setAtEnd(
      el.scrollLeft + el.clientWidth >= el.scrollWidth - EDGE_TOLERANCE_PX
    );
  }, []);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    // Years rise to the right, so open on the newest one
    el.scrollLeft = el.scrollWidth;
    update();
    if (typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(update);
    observer.observe(el);
    return () => observer.disconnect();
  }, [update]);

  const scrollByYear = useCallback(
    (direction: Direction) => {
      const el = ref.current;
      if (!el) return;
      // The border sits between the box edge and the scrolled content
      const left = el.getBoundingClientRect().left + el.clientLeft;
      const stickyWidth =
        el.querySelector('thead th')?.getBoundingClientRect().width ?? 0;
      const starts = [...el.querySelectorAll(`[${YEAR_START_ATTRIBUTE}]`)].map(
        (cell) =>
          cell.getBoundingClientRect().left - left + el.scrollLeft - stickyWidth
      );
      const maxScroll = el.scrollWidth - el.clientWidth;
      // Past the last (or before the first) year start, go to the edge itself
      const target =
        direction === 'next'
          ? (starts.find(
              (start) => start > el.scrollLeft + EDGE_TOLERANCE_PX
            ) ??
            (el.scrollLeft < maxScroll - EDGE_TOLERANCE_PX
              ? maxScroll
              : undefined))
          : (starts.findLast(
              (start) => start < el.scrollLeft - EDGE_TOLERANCE_PX
            ) ?? (el.scrollLeft > EDGE_TOLERANCE_PX ? 0 : undefined));
      if (target === undefined) return;
      // A year starting within the tolerance of an edge ends at that edge. The
      // browser clamps scrollWidth to its own, possibly fractional, right edge,
      // the same position the grid opens on.
      const destination =
        target >= maxScroll - EDGE_TOLERANCE_PX
          ? el.scrollWidth
          : target <= EDGE_TOLERANCE_PX
            ? 0
            : Math.round(target);

      const reduceMotion = window.matchMedia(
        '(prefers-reduced-motion: reduce)'
      ).matches;
      el.scrollTo({
        left: destination,
        behavior: reduceMotion ? 'auto' : 'smooth',
      });
      if (reduceMotion) {
        // An instant scroll has already moved, so refresh the buttons now
        update();
        return;
      }
      // Firefox can drop scroll events during a smooth scroll, so poll the
      // position until it settles rather than relying on scroll events alone
      let last = el.scrollLeft;
      let still = 0;
      const tick = () => {
        const current = ref.current;
        if (!current) return;
        still = current.scrollLeft === last ? still + 1 : 0;
        last = current.scrollLeft;
        update();
        if (still < 5) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    },
    [update]
  );

  return { ref, atStart, atEnd, onScroll: update, scrollByYear } as const;
}
