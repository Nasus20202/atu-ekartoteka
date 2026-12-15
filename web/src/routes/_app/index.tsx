import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/')({
  component: lazyRouteComponent(() => import('@/pages/page')),
  beforeLoad: guardFor('/'),
});
