import { PageHeader } from '@/components/layout/page-header';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PageHeaderSkeleton } from '@/components/skeletons/page-header-skeleton';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import type { ApartmentWithCharges } from '@/pages/dashboard/charges/charges-by-period';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';
import { useParams } from '@/platform/router/hooks';

const DASHBOARD_PATH = '/dashboard';

export function ApartmentChargesHeader() {
  const { apartmentId } = useParams<{ apartmentId: string }>();
  const {
    data: apartment,
    error,
    isLoading,
  } = useApiData<ApartmentWithCharges>(
    `/api/charges/apartments/${apartmentId}`
  );

  if (isLoading) return <PageHeaderSkeleton />;
  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (!apartment) return <PageHeaderSkeleton />;

  return (
    <PageHeader
      className={REVEAL_CLASS}
      title={formatApartmentLabel(apartment)}
      description={`${apartment.postalCode ?? ''} ${apartment.city ?? ''}`}
    />
  );
}
