import { getPaymentMonthlyChartData } from '@/components/charts/chart-data';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentChartSkeleton } from '@/components/payments/payment-chart-skeleton';
import { PaymentMonthlyChartCard } from '@/components/payments/payment-monthly-chart-card';
import { usePaymentDetails } from '@/components/payments/use-payment-details';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

export function PaymentChartSection() {
  const { data, error, isLoading } = usePaymentDetails();

  if (isLoading) return <PaymentChartSkeleton />;
  if (error && isApiForbidden(error)) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }
  if (!data) return <PaymentChartSkeleton />;

  return (
    <div className={REVEAL_CLASS}>
      <PaymentMonthlyChartCard
        data={getPaymentMonthlyChartData(data.payment)}
      />
    </div>
  );
}
