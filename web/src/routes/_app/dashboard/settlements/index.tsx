import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/settlements/')({
  component: lazyRouteComponent(
    () => import('@/pages/dashboard/settlements/page')
  ),
  beforeLoad: guardFor('/dashboard/settlements'),
});
