import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import { ensureAccount } from '@/platform/guards/use-account';
import type { RouterContext } from '@/platform/router/context';
import { warmReads } from '@/platform/router/loaders';

const USER_PATH = '/api/dashboard/user';
const CONTEXT_PATH = '/api/dashboard/context';
const CHARGE_TOTALS_PATH = '/api/dashboard/charge-totals';
const MONTHLY_CHARGES_PATH = '/api/dashboard/monthly-charges';
const VOTINGS_PATH = '/api/dashboard/votings';

/** The reads the dashboard sections start with; the votings only for an approved account. */
const DASHBOARD_READS = [
  USER_PATH,
  CONTEXT_PATH,
  CHARGE_TOTALS_PATH,
  MONTHLY_CHARGES_PATH,
] as const;

/** Loader of the dashboard page: warms the reads its sections show. */
export async function warmDashboard({ context }: { context: RouterContext }) {
  const account = await ensureAccount(context.queryClient).catch(() => null);
  await warmReads(context.queryClient, [
    ...DASHBOARD_READS,
    ...(isApprovedAccount(account) ? [VOTINGS_PATH] : []),
  ]);
}
