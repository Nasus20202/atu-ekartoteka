import { createFileRoute, Outlet } from '@tanstack/react-router';

import { validateSettlementSearch } from '@/components/settlements/settlement-search-params';
import SettlementsNotFound from '@/pages/dashboard/settlements/not-found';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute('/_app/dashboard/settlements')({
  component: Outlet,
  validateSearch: validateSettlementSearch,
  ...boundaryOf({ NotFound: SettlementsNotFound }),
});
