import { type ComponentType, useCallback } from 'react';
import {
  Navigate,
  useLocation,
  useNavigate,
  useRouteError,
} from 'react-router';

import { isApiNotFound } from '@/platform/api/api-error';
import { NotFoundSignal, RedirectSignal } from '@/platform/router/signals';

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

function toError(error: unknown): Error {
  return error instanceof Error ? error : new Error(String(error));
}

/**
 * The boundary of a route segment: shows its not-found page for `notFound()`
 * (and for a read answered with 404), follows `redirect()`, shows its error
 * page for anything else, and passes on what it has no page for.
 */
export function createRouteBoundary({
  NotFound,
  ErrorPage,
}: RouteBoundaryPages) {
  return function RouteBoundary() {
    const error = useRouteError();
    const navigate = useNavigate();
    const location = useLocation();

    // A new history entry makes the router render the segment again, and
    // gives its reads new keys, so a failed read is requested once more
    const reset = useCallback(() => {
      void navigate(
        { pathname: location.pathname, search: location.search },
        { replace: true, preventScrollReset: true }
      );
    }, [navigate, location.pathname, location.search]);

    if (error instanceof RedirectSignal) {
      return <Navigate to={error.path} replace />;
    }
    if (error instanceof NotFoundSignal || isApiNotFound(error)) {
      if (NotFound) return <NotFound />;
      throw error;
    }
    if (ErrorPage) {
      return <ErrorPage error={toError(error)} reset={reset} />;
    }
    throw error;
  };
}
