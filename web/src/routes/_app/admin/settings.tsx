import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/settings')({
  component: lazyRouteComponent(() => import('@/pages/admin/settings/page')),
  beforeLoad: guardFor('/admin/settings'),
});
