import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import PaymentsNotFound from '@/pages/dashboard/payments/[apartmentId]/[year]/not-found';
import { guardFor } from '@/platform/guards/route-guard';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute(
  '/_app/dashboard/payments/$apartmentId/$year'
)({
  component: lazyRouteComponent(
    () => import('@/pages/dashboard/payments/[apartmentId]/[year]/page')
  ),
  beforeLoad: guardFor('/dashboard/payments/:apartmentId/:year'),
  ...boundaryOf({ NotFound: PaymentsNotFound }),
});
