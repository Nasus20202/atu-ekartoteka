import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentTable } from '@/components/payments/payment-table';
import { usePaymentDetails } from '@/components/payments/use-payment-details';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

export function PaymentTableSection() {
  const { data, error, isLoading } = usePaymentDetails();

  if (isLoading) return <CardListSkeleton cards={1} rows={6} />;
  if (error && isApiForbidden(error)) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }
  if (!data) return <CardListSkeleton cards={1} rows={6} />;

  const { apartment, payment, cutoffPeriod } = data;

  return (
    <Card className={REVEAL_CLASS}>
      <CardHeader>
        <CardTitle>Wpłaty i naliczenia miesięczne</CardTitle>
        <CardDescription>
          Szczegółowy wykaz wpłat i naliczeń z bilansem
        </CardDescription>
      </CardHeader>
      <CardContent>
        <PaymentTable
          payment={payment}
          apartmentId={apartment.id}
          cutoffPeriod={cutoffPeriod}
        />
      </CardContent>
    </Card>
  );
}
