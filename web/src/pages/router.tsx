import type { RouterHistory } from '@tanstack/react-router';

import GlobalError from '@/pages/global-error';
import RootLayout from '@/pages/layout';
import NotFound from '@/pages/not-found';
import { APP_TREE } from '@/pages/routes';
import { createSegmentRouter } from '@/platform/router/create-router';

/** The application router: the root layout and its last-resort error page, then the pages. */
export function createAppRouter(history?: RouterHistory) {
  return createSegmentRouter({
    tree: APP_TREE,
    Root: RootLayout,
    RootError: GlobalError,
    NotFound,
    history,
  });
}
