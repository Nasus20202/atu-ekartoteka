import { PaymentsSummaryCard } from '@/components/dashboard/payments-summary-card';
import { PaymentsCardSkeleton } from '@/components/dashboard/skeletons/payments-card-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import type {
  DashboardContext,
  DashboardUser,
} from '@/lib/dashboard/types/dashboard';
import { buildApartmentBalances } from '@/pages/dashboard/dashboard-data';
import { isApiNotFoundError, useApiData } from '@/pages/dashboard/use-api-data';
import { useAccount } from '@/platform/guards/use-account';

const CONTEXT_PATH = '/api/dashboard/context';
const USER_PATH = '/api/dashboard/user';

export function PaymentsSection() {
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
    data: context,
    error: contextError,
    isLoading: contextLoading,
  } = useApiData<DashboardContext>(CONTEXT_PATH);

  if (accountError) throw accountError;
  if (userError && !isApiNotFoundError(userError)) throw userError;
  if (contextError) throw contextError;

  if (accountLoading || userLoading || contextLoading) {
    return <PaymentsCardSkeleton />;
  }
  if (!account || !user || !context || !isApprovedAccount(account)) {
    return null;
  }

  const apartmentBalances = buildApartmentBalances(
    user.apartments,
    context.currentPeriod
  );
  if (apartmentBalances.length === 0) return null;

  return (
    <div className={REVEAL_CLASS}>
      <PaymentsSummaryCard apartmentBalances={apartmentBalances} />
    </div>
  );
}
