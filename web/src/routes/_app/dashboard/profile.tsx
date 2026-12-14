import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/profile')({
  component: lazyRouteComponent(() => import('@/pages/dashboard/profile/page')),
  beforeLoad: guardFor('/dashboard/profile'),
});
