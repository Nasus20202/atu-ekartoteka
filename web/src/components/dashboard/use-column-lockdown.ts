import { useEffect, useRef } from 'react';

import { getColumnStickyTop } from '@/components/dashboard/column-lockdown';

const DESKTOP_QUERY = '(min-width: 1024px)';

/**
 * Makes both dashboard columns sticky on desktop with a top from
 * getColumnStickyTop, so the shorter one locks once its bottom is reached
 * while the taller one keeps scrolling. The browser does the locking on the
 * compositor; script only runs when a column or the viewport resizes, never
 * on scroll, which is what keeps the locked column from trembling.
 */
export function useColumnLockdown() {
  const mainRef = useRef<HTMLDivElement>(null);
  const asideRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const columns = [mainRef.current, asideRef.current].filter(
      (el): el is HTMLElement => el !== null
    );
    if (columns.length === 0) return;

    const clear = () => {
      for (const el of columns) {
        el.style.position = '';
        el.style.top = '';
      }
    };

    const update = () => {
      if (!window.matchMedia(DESKTOP_QUERY).matches) {
        clear();
        return;
      }
      for (const el of columns) {
        el.style.position = 'sticky';
        el.style.top = `${getColumnStickyTop(el.offsetHeight, window.innerHeight)}px`;
      }
    };

    update();
    window.addEventListener('resize', update);
    // The sections stream in behind Suspense boundaries, so heights change after mount.
    const observer =
      typeof ResizeObserver === 'undefined'
        ? undefined
        : new ResizeObserver(update);
    for (const el of columns) observer?.observe(el);

    return () => {
      window.removeEventListener('resize', update);
      observer?.disconnect();
      clear();
    };
  }, []);

  return { mainRef, asideRef } as const;
}
