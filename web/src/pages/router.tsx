import type { RouterHistory } from '@tanstack/react-router';

import { createRouterOf } from '@/platform/router/create-router';
import { routeTree } from '@/routeTree.gen';

/** The application router, built from the file-based route tree of `src/routes`. */
export function createAppRouter(history?: RouterHistory) {
  return createRouterOf(routeTree, history);
}
