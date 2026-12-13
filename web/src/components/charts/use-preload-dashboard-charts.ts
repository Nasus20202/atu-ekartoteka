import { useEffect } from 'react';

/** Upper bound on how long the preload waits for an idle slot. */
const IDLE_TIMEOUT_MS = 2000;
/** Delay before preloading where `requestIdleCallback` is unavailable. */
const FALLBACK_DELAY_MS = 1000;

/**
 * Loads the lazy chart chunks in the background. The imports name the same
 * modules `lazy()` loads, so the chunks (and recharts) are parsed while the
 * dashboard data is still fetching instead of on the first chart render.
 * A failed preload is swallowed: `lazy()` retries the import when the chart
 * actually renders, and a plain `import()` rejection never reaches the
 * `vite:preloadError` chunk-reload handling.
 */
function loadDashboardCharts() {
  void import('@/components/charts/balance-history-chart').catch(
    () => undefined
  );
  void import('@/components/charts/charge-trend-chart').catch(() => undefined);
  void import('@/components/charts/payment-monthly-balance-chart').catch(
    () => undefined
  );
}

/** Schedules the chart preload for an idle slot; returns the cancel function. */
function scheduleChartPreload(): () => void {
  if (typeof requestIdleCallback === 'function') {
    const handle = requestIdleCallback(loadDashboardCharts, {
      timeout: IDLE_TIMEOUT_MS,
    });
    return () => {
      if (typeof cancelIdleCallback === 'function') {
        cancelIdleCallback(handle);
      }
    };
  }
  const handle = setTimeout(loadDashboardCharts, FALLBACK_DELAY_MS);
  return () => clearTimeout(handle);
}

/** Preloads the dashboard chart chunks once the shell has painted. */
export function usePreloadDashboardCharts() {
  useEffect(() => scheduleChartPreload(), []);
}
