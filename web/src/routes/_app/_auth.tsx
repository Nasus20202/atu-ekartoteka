import { createFileRoute, lazyRouteComponent } from '@tanstack/react-router';

export const Route = createFileRoute('/_app/_auth')({
  component: lazyRouteComponent(() => import('@/pages/(auth)/layout')),
});
