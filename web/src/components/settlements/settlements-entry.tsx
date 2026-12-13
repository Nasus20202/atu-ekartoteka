import { PageHeader } from '@/components/layout/page-header';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { EmptyView } from '@/components/settlements/empty-view';
import { apartmentSettlementsPath } from '@/components/settlements/settlement-view-key';
import { SettlementsSkeleton } from '@/components/settlements/settlements-skeleton';
import { useDefaultApartment } from '@/components/settlements/use-tenant-settlements';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

/** Sends the tenant to their first apartment. */
export function SettlementsEntry() {
  const { data, error, isLoading } = useDefaultApartment();

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (isLoading || !data) return <SettlementsSkeleton />;

  if (data.apartmentId) {
    return <Navigate to={apartmentSettlementsPath(data.apartmentId)} replace />;
  }

  return (
    <div className={REVEAL_CLASS}>
      <PageHeader title="Rozliczenia" />
      <EmptyView message="Nie masz przypisanych lokali." />
    </div>
  );
}
