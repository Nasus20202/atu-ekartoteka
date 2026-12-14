import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/')({
  component: lazyRouteComponent(() => import('@/pages/admin/page')),
  beforeLoad: guardFor('/admin'),
});
