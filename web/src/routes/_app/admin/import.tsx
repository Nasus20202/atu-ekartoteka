import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/import')({
  component: lazyRouteComponent(() => import('@/pages/admin/import/page')),
  beforeLoad: guardFor('/admin/import'),
});
