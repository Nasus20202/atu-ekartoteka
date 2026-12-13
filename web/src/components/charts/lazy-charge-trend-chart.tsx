import { type ComponentType, lazy, Suspense } from 'react';

import {
  ChartPlaceholder,
  NAVIGABLE_CHART_PLACEHOLDER_CLASS,
} from '@/components/charts/chart-placeholder';

// recharts is large, so the chart is kept out of the initial page bundle
const ChargeTrendChart: ComponentType<{ data: unknown[]; series: unknown[] }> =
  lazy(() =>
    import('@/components/charts/charge-trend-chart').then((module) => ({
      default: module.ChargeTrendChart as ComponentType<{
        data: unknown[];
        series: unknown[];
      }>,
    }))
  );

/** The chart renders only in the browser (measured width), like `ssr: false`. */
export function LazyChargeTrendChart({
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
      <ChargeTrendChart data={data} series={series} />
    </Suspense>
  );
}
