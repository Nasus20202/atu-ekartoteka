import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

import { guardFor } from '@/platform/guards/route-guard';

export const Route = createFileRoute('/_app/admin/apartments/$hoaId/')({
  component: lazyRouteComponent(
    () => import('@/pages/admin/apartments/[hoaId]/page')
  ),
  beforeLoad: guardFor('/admin/apartments/:hoaId'),
});
