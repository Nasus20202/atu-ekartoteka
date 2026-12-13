import { type ComponentType, lazy, Suspense } from 'react';

import {
  ChartPlaceholder,
  NAVIGABLE_CHART_PLACEHOLDER_CLASS,
} from '@/components/charts/chart-placeholder';

// recharts is large, so the chart is kept out of the initial page bundle
const BalanceHistoryChart: ComponentType<{
  data: unknown[];
  series: unknown[];
}> = lazy(() =>
  import('@/components/charts/balance-history-chart').then((module) => ({
    default: module.BalanceHistoryChart as ComponentType<{
      data: unknown[];
      series: unknown[];
    }>,
  }))
);

/** The chart renders only in the browser (measured width), like `ssr: false`. */
export function LazyBalanceHistoryChart({
  data = [],
  series = [],
}: {
  data?: unknown[];
  series?: unknown[];
}) {
  return (
    <Suspense
      fallback={
        <ChartPlaceholder className={NAVIGABLE_CHART_PLACEHOLDER_CLASS} />
      }
    >
      <BalanceHistoryChart data={data} series={series} />
    </Suspense>
  );
}
