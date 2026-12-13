import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentApartmentDetailsCard } from '@/components/payments/payment-apartment-details-card';
import { usePaymentDetails } from '@/components/payments/use-payment-details';
import { SkeletonCard } from '@/components/skeletons/skeleton-card';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

export function PaymentApartmentSection() {
  const { data, error, isLoading } = usePaymentDetails();

  if (isLoading) return <SkeletonCard description={false} />;
  if (error && isApiForbidden(error)) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }
  if (!data) return <SkeletonCard description={false} />;

  const { apartment } = data;

  return (
    <div className={REVEAL_CLASS}>
      <PaymentApartmentDetailsCard
        address={apartment.address ?? ''}
        building={apartment.building}
        number={apartment.number}
        postalCode={apartment.postalCode ?? ''}
        city={apartment.city ?? ''}
        shareRatio={apartment.shareRatio}
      />
    </div>
  );
}
