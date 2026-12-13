import { useRouter as useRouterInstance } from '@tanstack/react-router';
import { useMemo } from 'react';

import { refreshApiData } from '@/platform/api/api-keys';
import { toLocation } from '@/platform/router/location';

interface NavigateOptions {
  /** `false` keeps the scroll position, as in `next/navigation`. */
  scroll?: boolean;
}

export interface AppRouter {
  push(href: string, options?: NavigateOptions): void;
  replace(href: string, options?: NavigateOptions): void;
  back(): void;
  forward(): void;
  /** Loads the data on screen again; what was cached for other pages is dropped. */
  refresh(): void;
  /** Starts loading the target's route chunk and data now, before navigation. */
  prefetch(href: string): void;
}

/** Revalidates every API read; content on screen stays while it refetches. */
function refreshAllData() {
  void refreshApiData();
}

/**
 * `useRouter` of `next/navigation` on TanStack Router; the object is stable.
 * `push` and `replace` only ever open a path of this application: a target
 * that could name another origin opens the home page instead.
 */
export function useRouter(): AppRouter {
  const router = useRouterInstance();

  return useMemo<AppRouter>(
    () => ({
      push: (href, options) =>
        void router.navigate({
          ...toLocation(href),
          resetScroll: options?.scroll !== false,
        }),
      replace: (href, options) =>
        void router.navigate({
          ...toLocation(href),
          replace: true,
          resetScroll: options?.scroll !== false,
        }),
      back: () => router.history.back(),
      forward: () => router.history.forward(),
      refresh: refreshAllData,
      prefetch: (href) =>
        void router.preloadRoute(toLocation(href)).catch(() => undefined),
    }),
    [router]
  );
}
