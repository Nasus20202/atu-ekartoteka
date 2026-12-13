import { useRouterState } from '@tanstack/react-router';

import { AppBusy } from '@/platform/app/app-busy';

/**
 * Marks the page busy while the router resolves a location (guards, loaders,
 * redirects), so a caller that waits for the page does not see the previous
 * or an empty view as settled. The current view stays visible meanwhile.
 */
export function RouterBusy() {
  const pending = useRouterState({
    select: (state) => state.status === 'pending',
  });
  return pending ? <AppBusy reason="guard" /> : null;
}
