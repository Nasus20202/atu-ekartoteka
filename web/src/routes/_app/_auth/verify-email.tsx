import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/_auth/verify-email')({
  component: lazyRouteComponent(
    () => import('@/pages/(auth)/verify-email/page')
  ),
  beforeLoad: guardFor('/verify-email'),
});
