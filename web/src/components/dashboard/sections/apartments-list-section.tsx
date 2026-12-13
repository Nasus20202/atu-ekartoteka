import { ApartmentsSection } from '@/components/dashboard/apartments-section';
import { ApartmentsCardSkeleton } from '@/components/dashboard/skeletons/apartments-card-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import type {
  DashboardUser,
  MonthlyCharges,
} from '@/lib/dashboard/types/dashboard';
import { withMonthlyCharges } from '@/pages/dashboard/dashboard-data';
import { isApiNotFoundError, useApiData } from '@/pages/dashboard/use-api-data';
import { useAccount } from '@/platform/guards/use-account';

const USER_PATH = '/api/dashboard/user';
const MONTHLY_CHARGES_PATH = '/api/dashboard/monthly-charges';

export function ApartmentsListSection() {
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
  const {
    data: monthlyCharges,
    error: monthlyError,
    isLoading: monthlyLoading,
  } = useApiData<MonthlyCharges>(MONTHLY_CHARGES_PATH);

  if (accountError) throw accountError;
  if (userError && !isApiNotFoundError(userError)) throw userError;
  if (monthlyError && !isApiNotFoundError(monthlyError)) throw monthlyError;

  if (accountLoading || userLoading || monthlyLoading) {
    return <ApartmentsCardSkeleton />;
  }
  if (!account || !isApprovedAccount(account)) return null;

  const apartments = withMonthlyCharges(
    user?.apartments ?? [],
    monthlyCharges ?? []
  );

  return (
    <div className={REVEAL_CLASS}>
      <ApartmentsSection apartments={apartments} />
    </div>
  );
}
