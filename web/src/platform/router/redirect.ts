import { redirect } from '@tanstack/react-router';

import { toLocation } from '@/platform/router/location';

/** A redirect that replaces the current entry, for `throw redirectTo(path)` in a guard or loader. */
export function redirectTo(href: string) {
  return redirect({ ...toLocation(href), replace: true });
}
