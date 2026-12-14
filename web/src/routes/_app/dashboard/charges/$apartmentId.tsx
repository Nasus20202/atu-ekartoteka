import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import ChargesError from '@/pages/dashboard/charges/[apartmentId]/error';
import ChargesNotFound from '@/pages/dashboard/charges/[apartmentId]/not-found';
import { guardFor } from '@/platform/guards/route-guard';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute('/_app/dashboard/charges/$apartmentId')({
  component: lazyRouteComponent(
    () => import('@/pages/dashboard/charges/[apartmentId]/page')
  ),
  beforeLoad: guardFor('/dashboard/charges/:apartmentId'),
  ...boundaryOf({ NotFound: ChargesNotFound, ErrorPage: ChargesError }),
});
