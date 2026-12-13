import { REVEAL_CLASS } from '@/components/layout/reveal';
import { SettlementsSkeleton } from '@/components/settlements/settlements-skeleton';
import { TenantSettlementsShell } from '@/components/settlements/tenant-settlements-shell';
import { useTenantSettlements } from '@/components/settlements/use-tenant-settlements';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
} from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

/** The tenant's own apartment of the address and its settlements. */
export function TenantSettlementsSection() {
  const { data, error, isLoading } = useTenantSettlements();

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    // An apartment of someone else is not found, and nothing of it is read
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (isLoading || !data) return <SettlementsSkeleton />;

  const { apartments, apartment } = data;

  return (
    <div key={apartment.id} className={REVEAL_CLASS}>
      <TenantSettlementsShell
        apartmentId={apartment.id}
        apartments={apartments.map((own) => ({
          value: own.id,
          label: formatApartmentLabel(own),
        }))}
        owner={apartment.owner}
        hoaName={apartment.homeownersAssociation?.name ?? ''}
        data={data.data}
      />
    </div>
  );
}
