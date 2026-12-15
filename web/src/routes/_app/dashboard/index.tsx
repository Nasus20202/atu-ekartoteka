import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { warmDashboard } from '@/pages/dashboard/warm-dashboard';
import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/')({
  component: lazyRouteComponent(() => import('@/pages/dashboard/page')),
  beforeLoad: guardFor('/dashboard'),
  loader: warmDashboard,
});
