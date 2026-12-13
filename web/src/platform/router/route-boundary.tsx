import { isNotFound, useRouter } from '@tanstack/react-router';
import type { ComponentType, ReactNode } from 'react';

import { isApiNotFound } from '@/platform/api/api-error';

export interface ErrorPageProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export interface RouteBoundaryPages {
  /** The `not-found.tsx` of the segment */
  NotFound?: ComponentType;
  /** The `error.tsx` of the segment */
  ErrorPage?: ComponentType<ErrorPageProps>;
}

export interface RouteErrorProps {
  error: unknown;
  reset: () => void;
}

/** The thrown value as an `Error`, for the error pages. */
export function toError(error: unknown): Error {
  return error instanceof Error ? error : new Error(String(error));
}

/**
 * Rethrows an error the segment has no page for, so the nearest segment above
 * with an error page shows it (a React error boundary passes what its fallback
 * throws on to its parent).
 */
export function passUpError({ error }: RouteErrorProps): ReactNode {
  throw error;
}

/**
 * The boundary props of a segment, as TanStack Router takes them: its
 * not-found page for `notFound()` (and for a read answered with 404), its
 * error page for anything else. A segment with neither has no boundary.
 */
export function boundaryOf({ NotFound, ErrorPage }: RouteBoundaryPages) {
  if (!NotFound && !ErrorPage) return {};

  return {
    ...(NotFound ? { notFoundComponent: NotFound } : {}),
    errorComponent: function RouteError({ error, reset }: RouteErrorProps) {
      const router = useRouter();

      if (isNotFound(error) || isApiNotFound(error)) {
        if (NotFound) return <NotFound />;
        throw error;
      }
      if (ErrorPage) {
        // A new history entry would be shown again; invalidating reloads the loaders
        const retry = () => {
          void router.invalidate();
          reset();
        };
        return <ErrorPage error={toError(error)} reset={retry} />;
      }
      throw error;
    },
  };
}
