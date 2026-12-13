import { NotificationsSidebar } from '@/components/dashboard/notifications-sidebar';
import { NotificationsCardSkeleton } from '@/components/dashboard/skeletons/notifications-card-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import type { DashboardUser } from '@/lib/dashboard/types/dashboard';
import { buildDashboardNotifications } from '@/pages/dashboard/dashboard-data';
import { isApiNotFoundError, useApiData } from '@/pages/dashboard/use-api-data';
import { useAccount } from '@/platform/guards/use-account';

const USER_PATH = '/api/dashboard/user';

export function NotificationsSection() {
  const {
    account,
    error: accountError,
    isLoading: accountLoading,
  } = useAccount();
  const {
    data: user,
    error: userError,
    isLoading: userLoading,
  } = useApiData<DashboardUser>(USER_PATH);

  if (accountError) throw accountError;
  if (userError && !isApiNotFoundError(userError)) throw userError;

  if (accountLoading || userLoading) return <NotificationsCardSkeleton />;
  if (!account || !user || !isApprovedAccount(account)) return null;

  const notifications = buildDashboardNotifications(user.apartments);
  if (notifications.length === 0) return null;

  return (
    <div className={REVEAL_CLASS}>
      <NotificationsSidebar notifications={notifications} />
    </div>
  );
}
