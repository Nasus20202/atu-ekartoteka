import { type ComponentType, lazy, Suspense } from 'react';

import {
  ChartPlaceholder,
  PAYMENT_CHART_PLACEHOLDER_CLASS,
} from '@/components/charts/chart-placeholder';

// recharts is large, so the chart is kept out of the initial page bundle
const PaymentMonthlyBalanceChart: ComponentType<{ data: unknown[] }> = lazy(
  () =>
    import('@/components/charts/payment-monthly-balance-chart').then(
      (module) => ({
        default: module.PaymentMonthlyBalanceChart as ComponentType<{
          data: unknown[];
        }>,
      })
    )
);

/** The chart renders only in the browser (measured width), like `ssr: false`. */
export function LazyPaymentMonthlyBalanceChart({
  data = [],
}: {
  data?: unknown[];
}) {
  return (
    <Suspense
      fallback={
        <ChartPlaceholder className={PAYMENT_CHART_PLACEHOLDER_CLASS} />
      }
    >
      <PaymentMonthlyBalanceChart data={data} />
    </Suspense>
  );
}
