import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/votings/')({
  component: lazyRouteComponent(() => import('@/pages/dashboard/votings/page')),
  beforeLoad: guardFor('/dashboard/votings'),
});
