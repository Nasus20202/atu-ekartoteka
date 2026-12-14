import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/reset-password')({
  component: lazyRouteComponent(
    () => import('@/pages/(auth)/reset-password/page')
  ),
  beforeLoad: guardFor('/reset-password'),
});
