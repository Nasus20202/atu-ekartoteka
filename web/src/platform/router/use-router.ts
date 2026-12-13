import { useMemo } from 'react';
import { useNavigate } from 'react-router';

import { toLocalPath } from '@/lib/shared/local-path';
import { refreshApiData } from '@/platform/api/api-keys';
import { prefetchPage } from '@/platform/router/segment';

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
  /** Starts loading the target's route chunk now, before navigation. */
  prefetch(href: string): void;
}

/** Revalidates every API read; content on screen stays while it refetches. */
function refreshAllData() {
  void refreshApiData();
}

/**
 * `useRouter` of `next/navigation` on React Router; the object is stable.
 * `push` and `replace` only ever open a path of this application: a target
 * that could name another origin opens the home page instead. (The history
 * API refuses such a target and the router would then load it as a document.)
 */
export function useRouter(): AppRouter {
  const navigate = useNavigate();

  return useMemo<AppRouter>(
    () => ({
      push: (href, options) =>
        void navigate(toLocalPath(href), {
          preventScrollReset: options?.scroll === false,
        }),
      replace: (href, options) =>
        void navigate(toLocalPath(href), {
          replace: true,
          preventScrollReset: options?.scroll === false,
        }),
      back: () => void navigate(-1),
      forward: () => void navigate(1),
      refresh: refreshAllData,
      prefetch: (href) =>
        prefetchPage(toLocalPath(href).split(/[?#]/)[0] || '/'),
    }),
    [navigate]
  );
}
