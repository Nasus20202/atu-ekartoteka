import { Loader2, XCircle } from 'lucide-react';
import { useEffect, useEffectEvent, useRef } from 'react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

const PREFETCH_MARGIN_PX = 200;
// WebKit can miss the sentinel moving into view after layout settles, with no
// render or scroll to notice it either, so it is also measured on this beat.
const RECHECK_INTERVAL_MS = 500;

function isNearViewport(target: HTMLElement) {
  const { top, bottom } = target.getBoundingClientRect();
  return (
    top < window.innerHeight + PREFETCH_MARGIN_PX &&
    bottom > -PREFETCH_MARGIN_PX
  );
}

interface InfiniteScrollSentinelProps {
  hasMore: boolean;
  loading: boolean;
  error: string | null;
  onLoadMore: () => void;
}

/** Loads the next page when scrolled into view, with a manual fallback. */
export function InfiniteScrollSentinel({
  hasMore,
  loading,
  error,
  onLoadMore,
}: InfiniteScrollSentinelProps) {
  const targetRef = useRef<HTMLDivElement>(null);
  const autoLoad = hasMore && !loading && !error;
  const handleVisible = useEffectEvent(onLoadMore);

  useEffect(() => {
    const target = targetRef.current;
    if (!autoLoad || !target || typeof IntersectionObserver === 'undefined') {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) handleVisible();
      },
      { rootMargin: `${PREFETCH_MARGIN_PX}px` }
    );
    observer.observe(target);
    return () => observer.disconnect();
  }, [autoLoad]);

  // The observer reports only crossings. When a page arrives and the sentinel
  // is still in view, nothing crosses (WebKit can also batch the loading flag
  // away), so every render measures it as well.
  useEffect(() => {
    const target = targetRef.current;
    if (autoLoad && target && isNearViewport(target)) handleVisible();
  });

  useEffect(() => {
    if (!autoLoad) return;
    const timer = window.setInterval(() => {
      const target = targetRef.current;
      if (target && isNearViewport(target)) handleVisible();
    }, RECHECK_INTERVAL_MS);
    return () => window.clearInterval(timer);
  }, [autoLoad]);

  if (!hasMore && !loading && !error) return null;

  return (
    <div
      ref={targetRef}
      className="mt-6 flex flex-col items-center gap-3"
      data-testid="infinite-scroll-sentinel"
    >
      {error && (
        <Alert variant="destructive">
          <XCircle className="h-4 w-4" />
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      <div aria-live="polite">
        {loading ? (
          <span className="flex items-center gap-2 text-sm text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            Ładowanie...
          </span>
        ) : (
          hasMore && (
            <Button variant="outline" size="sm" onClick={onLoadMore}>
              Pokaż więcej
            </Button>
          )
        )}
      </div>
    </div>
  );
}
