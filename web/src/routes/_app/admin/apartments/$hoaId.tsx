import { createFileRoute, Outlet } from '@tanstack/react-router';

import AdminHoaNotFound from '@/pages/admin/apartments/[hoaId]/not-found';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute('/_app/admin/apartments/$hoaId')({
  component: Outlet,
  ...boundaryOf({ NotFound: AdminHoaNotFound }),
});
