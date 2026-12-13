import { lazy, Suspense } from 'react';

// Both are null outside development, so their dynamic imports are removed from
// the production bundle.
const QueryDevtools = import.meta.env.DEV
  ? lazy(() =>
      import('@tanstack/react-query-devtools').then(
        ({ ReactQueryDevtools }) => ({ default: ReactQueryDevtools })
      )
    )
  : null;

const RouterDevtools = import.meta.env.DEV
  ? lazy(() =>
      import('@tanstack/react-router-devtools').then(
        ({ TanStackRouterDevtools }) => ({ default: TanStackRouterDevtools })
      )
    )
  : null;

/** The Query and Router devtools panels, closed until opened; rendered in development only. */
export function DevTools() {
  if (!QueryDevtools || !RouterDevtools) {
    return null;
  }

  return (
    <Suspense fallback={null}>
      <QueryDevtools initialIsOpen={false} />
      <RouterDevtools initialIsOpen={false} />
    </Suspense>
  );
}
