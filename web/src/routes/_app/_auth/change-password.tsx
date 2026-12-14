import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/change-password')({
  component: lazyRouteComponent(
    () => import('@/pages/(auth)/change-password/page')
  ),
  beforeLoad: guardFor('/change-password'),
});
