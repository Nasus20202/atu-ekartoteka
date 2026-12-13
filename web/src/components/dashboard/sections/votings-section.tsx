import { VotingsCardSkeleton } from '@/components/dashboard/skeletons/votings-card-skeleton';
import { VotingsCard } from '@/components/dashboard/votings-card';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import type { TenantVotingDto } from '@/lib/voting/dto/tenant-voting-dto';
import { isApiNotFoundError, useApiData } from '@/pages/dashboard/use-api-data';
import { useAccount } from '@/platform/guards/use-account';

const VOTINGS_PATH = '/api/dashboard/votings';

export function VotingsSection() {
  const {
    account,
    error: accountError,
    isLoading: accountLoading,
  } = useAccount();
  const approved = account ? isApprovedAccount(account) : false;
  const {
    data: votings,
    error,
    isLoading,
  } = useApiData<TenantVotingDto[]>(approved ? VOTINGS_PATH : null);

  if (accountError) throw accountError;
  if (error && !isApiNotFoundError(error)) throw error;

  if (accountLoading || (approved && isLoading)) {
    return <VotingsCardSkeleton />;
  }
  if (!account || !approved || !votings || votings.length === 0) {
    return null;
  }

  return (
    <div className={REVEAL_CLASS}>
      <VotingsCard votings={votings} />
    </div>
  );
}
