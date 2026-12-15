import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/apartments/')({
  component: lazyRouteComponent(() => import('@/pages/admin/apartments/page')),
  beforeLoad: guardFor('/admin/apartments'),
});
