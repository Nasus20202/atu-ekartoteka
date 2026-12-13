import { useLocation } from '@tanstack/react-router';
import { useLayoutEffect } from 'react';

import { PAGE_TITLES } from '@/lib/shared/document-title';
import { findRoute } from '@/platform/title/routes';
import { pushPageTitle, setRouteTitle } from '@/platform/title/title-store';

/**
 * Sets the title of the page on screen: `useDocumentTitle(hoa.name)`.
 * Nothing changes while `title` is empty (the data is still loading), and the
 * route's own title returns when the component unmounts.
 */
export function useDocumentTitle(title: string | null | undefined) {
  useLayoutEffect(() => {
    if (!title) return;
    return pushPageTitle(title);
  }, [title]);
}

/** Keeps `document.title` equal to the title of the matched route in `@routes`. */
export function useRouteTitle() {
  const pathname = useLocation({ select: (location) => location.pathname });

  useLayoutEffect(() => {
    const route = findRoute(pathname);
    setRouteTitle(route ? route.title : PAGE_TITLES.notFound);
  }, [pathname]);
}
