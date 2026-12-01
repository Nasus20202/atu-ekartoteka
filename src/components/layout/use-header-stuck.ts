'use client';

import { useEffect, useRef, useState } from 'react';

const NAVBAR_HEIGHT_PX = 65;

export function useHeaderStuck() {
  const sentinelRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const stuckRef = useRef(false);
  const [isStuck, setIsStuck] = useState(false);
  const [restingHeight, setRestingHeight] = useState<number>();

  useEffect(() => {
    const sentinel = sentinelRef.current;
    if (!sentinel) return;

    const apply = (stuck: boolean) => {
      if (stuck === stuckRef.current) return;
      // The bar compacts only after this state is rendered, so the content still
      // holds its resting height here. Measuring it later can catch a transient
      // layout, such as a font swap or a resized viewport, and pin the shell at
      // a height it never settles back to.
      if (stuck && contentRef.current) {
        setRestingHeight(contentRef.current.offsetHeight);
      }
      stuckRef.current = stuck;
      setIsStuck(stuck);
    };

    // The observer only reports crossings of the navbar edge. WebKit can miss
    // the way back when the page scrolls twice in quick succession, so every
    // scroll also measures the sentinel. Its entries can also arrive after a
    // later scroll was measured, so the observer measures too instead of
    // trusting the possibly stale entry.
    const measure = () =>
      apply(sentinel.getBoundingClientRect().top < NAVBAR_HEIGHT_PX);

    let observer: IntersectionObserver | undefined;
    if (typeof IntersectionObserver !== 'undefined') {
      observer = new IntersectionObserver(measure, {
        rootMargin: `-${NAVBAR_HEIGHT_PX}px 0px 0px 0px`,
      });
      observer.observe(sentinel);
    }

    measure();
    window.addEventListener('scroll', measure, { passive: true });
    window.addEventListener('resize', measure);
    return () => {
      observer?.disconnect();
      window.removeEventListener('scroll', measure);
      window.removeEventListener('resize', measure);
    };
  }, []);

  return { sentinelRef, contentRef, isStuck, restingHeight } as const;
}
