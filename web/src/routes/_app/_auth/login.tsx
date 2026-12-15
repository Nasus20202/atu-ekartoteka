import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/login')({
  component: lazyRouteComponent(() => import('@/pages/(auth)/login/page')),
  beforeLoad: guardFor('/login'),
});
