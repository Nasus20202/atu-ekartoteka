import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/votings/$votingId/edit')({
  component: lazyRouteComponent(
    () => import('@/pages/admin/votings/[votingId]/edit/page')
  ),
  beforeLoad: guardFor('/admin/votings/:votingId/edit'),
});
