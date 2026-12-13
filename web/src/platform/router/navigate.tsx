import { Navigate as RouterNavigate } from '@tanstack/react-router';

import { toLocation } from '@/platform/router/location';

interface NavigateProps {
  /** A path of this application, with an optional query and hash */
  to: string;
  replace?: boolean;
}

/** Navigates on render to a path of this application; renders nothing. */
export function Navigate({ to, replace }: NavigateProps) {
  const target = toLocation(to);
  return (
    <RouterNavigate
      to={target.to}
      search={target.search}
      hash={target.hash}
      replace={replace}
    />
  );
}
