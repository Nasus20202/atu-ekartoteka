import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/forgot-password')({
  component: lazyRouteComponent(
    () => import('@/pages/(auth)/forgot-password/page')
  ),
  beforeLoad: guardFor('/forgot-password'),
});
