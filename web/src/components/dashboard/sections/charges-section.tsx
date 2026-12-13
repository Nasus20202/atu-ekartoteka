import { getChargeTrendByApartment } from '@/components/charts/chart-data';
import { ChargesSummaryCard } from '@/components/dashboard/charges-summary-card';
import { ChargesCardSkeleton } from '@/components/dashboard/skeletons/charges-card-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import type {
  ChargeTotals,
  DashboardContext,
  DashboardUser,
  MonthlyCharges,
} from '@/lib/dashboard/types/dashboard';
import {
  getPeriodTotal,
  withMonthlyCharges,
} from '@/pages/dashboard/dashboard-data';
import { isApiNotFoundError, useApiData } from '@/pages/dashboard/use-api-data';
import { useAccount } from '@/platform/guards/use-account';

const CONTEXT_PATH = '/api/dashboard/context';
const USER_PATH = '/api/dashboard/user';
const CHARGE_TOTALS_PATH = '/api/dashboard/charge-totals';
const MONTHLY_CHARGES_PATH = '/api/dashboard/monthly-charges';

export function ChargesSection() {
  const {
    account,
    error: accountError,
    isLoading: accountLoading,
  } = useAccount();
  const {
    data: context,
    error: contextError,
    isLoading: contextLoading,
  } = useApiData<DashboardContext>(CONTEXT_PATH);
  const {
    data: user,
    error: userError,
    isLoading: userLoading,
  } = useApiData<DashboardUser>(USER_PATH);
  const {
    data: totals,
    error: totalsError,
    isLoading: totalsLoading,
  } = useApiData<ChargeTotals>(CHARGE_TOTALS_PATH);
  const {
    data: monthlyCharges,
    error: monthlyError,
    isLoading: monthlyLoading,
  } = useApiData<MonthlyCharges>(MONTHLY_CHARGES_PATH);

  if (accountError) throw accountError;
  if (contextError) throw contextError;
  if (userError && !isApiNotFoundError(userError)) throw userError;
  if (totalsError) throw totalsError;
  if (monthlyError && !isApiNotFoundError(monthlyError)) throw monthlyError;

  if (
    accountLoading ||
    contextLoading ||
    userLoading ||
    totalsLoading ||
    monthlyLoading
  ) {
    return <ChargesCardSkeleton />;
  }
  if (!account || !isApprovedAccount(account) || !context || !totals) {
    return null;
  }

  const apartments = withMonthlyCharges(
    user?.apartments ?? [],
    monthlyCharges ?? []
  );
  if (apartments.length === 0) return null;

  const currentMonth = getPeriodTotal(totals, context.currentPeriod);
  const previousMonth = getPeriodTotal(totals, context.previousPeriod);
  const trend = getChargeTrendByApartment(apartments, context.currentPeriod);

  return (
    <div className={REVEAL_CLASS}>
      <ChargesSummaryCard
        currentPeriod={context.currentPeriod}
        previousPeriod={context.previousPeriod}
        currentMonthCount={currentMonth.count}
        previousMonthCount={previousMonth.count}
        currentMonthTotal={currentMonth.total}
        previousMonthTotal={previousMonth.total}
        trendData={trend.data}
        trendSeries={trend.series}
      />
    </div>
  );
}
