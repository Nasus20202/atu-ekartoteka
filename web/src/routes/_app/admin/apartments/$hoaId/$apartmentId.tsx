import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { validateSettlementSearch } from '@/components/settlements/settlement-search-params';
import AdminApartmentNotFound from '@/pages/admin/apartments/[hoaId]/[apartmentId]/not-found';
import { guardFor } from '@/platform/guards/route-guard';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute(
  '/_app/admin/apartments/$hoaId/$apartmentId'
)({
  component: lazyRouteComponent(
    () => import('@/pages/admin/apartments/[hoaId]/[apartmentId]/page')
  ),
  beforeLoad: guardFor('/admin/apartments/:hoaId/:apartmentId'),
  validateSearch: validateSettlementSearch,
  ...boundaryOf({ NotFound: AdminApartmentNotFound }),
});
