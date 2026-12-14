import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/charges/')({
  component: lazyRouteComponent(() => import('@/pages/dashboard/charges/page')),
  beforeLoad: guardFor('/dashboard/charges'),
});
