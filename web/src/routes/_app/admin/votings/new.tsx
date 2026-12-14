import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/votings/new')({
  component: lazyRouteComponent(() => import('@/pages/admin/votings/new/page')),
  beforeLoad: guardFor('/admin/votings/new'),
});
