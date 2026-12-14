import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/register')({
  component: lazyRouteComponent(() => import('@/pages/(auth)/register/page')),
  beforeLoad: guardFor('/register'),
});
