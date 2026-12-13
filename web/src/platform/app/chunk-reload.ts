const RELOADED_KEY = 'atu:chunk-reloaded';

/** Whether the chunk at `href` no longer exists (stale shell after a deploy). */
export type ChunkProbe = (href: string) => Promise<boolean>;

const probeGone: ChunkProbe = async (href) => {
  try {
    const response = await fetch(href, { cache: 'no-store' });
    return response.status === 404;
  } catch {
    return false;
  }
};

function payloadHref(event: Event): string | null {
  const payload = (event as Event & { payload?: unknown }).payload;
  if (payload instanceof HTMLLinkElement) return payload.href;
  return null;
}

/** The URL of the most recent failed preload/script resource, if any. */
function lastFailedChunkHref(): string | null {
  const entries = performance.getEntriesByType(
    'resource'
  ) as PerformanceResourceTiming[];
  for (let index = entries.length - 1; index >= 0; index--) {
    const entry = entries[index];
    if (
      (entry.initiatorType === 'link' || entry.initiatorType === 'script') &&
      entry.transferSize === 0
    ) {
      return entry.name;
    }
  }
  return null;
}

/**
 * The running entry script. A failure without a known chunk URL (an aborted
 * import, or Safari, whose error names no URL) is checked against it: after a
 * release the entry it started from is gone along with its other chunks.
 */
function entryScriptHref(): string | null {
  const script = document.querySelector<HTMLScriptElement>(
    'script[type="module"][src]'
  );
  return script?.src ?? null;
}

/**
 * After a release a browser can hold a shell whose chunks are gone. The first
 * genuinely missing chunk reloads the page to fetch the new shell; a second
 * failure is a real error and is left to the error boundary. A chunk aborted
 * because the user navigated away still exists (and the page is unloading),
 * so neither the probe nor a reload happens then.
 */
export function reloadOnceOnChunkError(
  target: Pick<Window, 'addEventListener'> = window,
  reload: () => void = () => window.location.reload(),
  isGone: ChunkProbe = probeGone
) {
  let unloading = false;
  target.addEventListener('pagehide', () => {
    unloading = true;
  });
  target.addEventListener('vite:preloadError', (event) => {
    void (async () => {
      if (unloading) return;
      const href =
        payloadHref(event) ?? lastFailedChunkHref() ?? entryScriptHref();
      if (href === null || !(await isGone(href))) {
        return;
      }
      if (unloading) return;
      try {
        if (sessionStorage.getItem(RELOADED_KEY)) return;
        sessionStorage.setItem(RELOADED_KEY, String(Date.now()));
      } catch {
        return;
      }
      event.preventDefault();
      reload();
    })();
  });
}
