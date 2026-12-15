import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/users/management')({
  component: lazyRouteComponent(
    () => import('@/pages/admin/users/management/page')
  ),
  beforeLoad: guardFor('/admin/users/management'),
});
