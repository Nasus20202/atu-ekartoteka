import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/votings/confirm/$token')({
  component: lazyRouteComponent(
    () => import('@/pages/dashboard/votings/confirm/[token]/page')
  ),
  beforeLoad: guardFor('/dashboard/votings/confirm/:token'),
});
