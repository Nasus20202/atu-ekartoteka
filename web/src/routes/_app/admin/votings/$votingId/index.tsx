import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/votings/$votingId/')({
  component: lazyRouteComponent(
    () => import('@/pages/admin/votings/[votingId]/page')
  ),
  beforeLoad: guardFor('/admin/votings/:votingId'),
});
