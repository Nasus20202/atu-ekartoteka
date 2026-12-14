import { createFileRoute, Outlet } from '@tanstack/react-router';

import ErrorPage from '@/pages/error';
import NotFound from '@/pages/not-found';
import { boundaryOf } from '@/platform/router/route-boundary';

export const Route = createFileRoute('/_app')({
  component: Outlet,
  ...boundaryOf({ NotFound: NotFound, ErrorPage: ErrorPage }),
});
