import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/dashboard/votings/$votingId')({
  component: lazyRouteComponent(
    () => import('@/pages/dashboard/votings/[votingId]/page')
  ),
  beforeLoad: guardFor('/dashboard/votings/:votingId'),
});
