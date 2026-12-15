import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/privacy/')({
  component: lazyRouteComponent(() => import('@/pages/privacy/page')),
  beforeLoad: guardFor('/privacy'),
});
