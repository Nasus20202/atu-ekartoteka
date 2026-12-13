import { isAdminRole } from '@/lib/auth/rules/admin-access';
import type { UserRole } from '@/lib/auth/types/account';

export const DASHBOARD_PATH = '/dashboard';
const ADMIN_HOME_PATH = '/admin/apartments';

/** Where `/` leads a signed-in user: the admin area for an admin, the dashboard otherwise. */
export function homePathFor(
  account: { role: UserRole } | null | undefined
): string {
  return isAdminRole(account?.role) ? ADMIN_HOME_PATH : DASHBOARD_PATH;
}
