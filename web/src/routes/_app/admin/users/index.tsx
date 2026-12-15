import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/users/')({
  component: lazyRouteComponent(() => import('@/pages/admin/users/page')),
  beforeLoad: guardFor('/admin/users'),
});
