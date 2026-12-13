import { PageHeader } from '@/components/layout/page-header';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentYearSelect } from '@/components/payments/payment-year-select';
import { usePaymentDetails } from '@/components/payments/use-payment-details';
import { PageHeaderSkeleton } from '@/components/skeletons/page-header-skeleton';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

export function PaymentDetailsHeader() {
  const { data, error, isLoading } = usePaymentDetails();

  if (isLoading) return <PageHeaderSkeleton />;
  if (error && isApiForbidden(error)) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }
  if (!data) return <PageHeaderSkeleton />;

  const { apartment, payment, paymentYears } = data;

  return (
    <PageHeader
      className={REVEAL_CLASS}
      title={`Wpłaty - ${formatApartmentLabel(apartment)}`}
      description={`Szczegóły wpłat za rok ${payment.year}`}
      action={
        paymentYears.length > 1 && (
          <PaymentYearSelect
            apartmentId={apartment.id}
            year={payment.year}
            years={paymentYears}
          />
        )
      }
    />
  );
}
