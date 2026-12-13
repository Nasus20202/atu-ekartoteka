import { UserStatusSection } from '@/components/account/user-status-section';
import { StatusCardSkeleton } from '@/components/dashboard/skeletons/status-card-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { useAccount } from '@/platform/guards/use-account';

export function AccountStatusSection() {
  const { account, error, isLoading } = useAccount();

  if (error) throw error;
  if (isLoading || account === undefined) return <StatusCardSkeleton />;
  if (!account) return null;

  return (
    <div className={REVEAL_CLASS}>
      <UserStatusSection
        name={account.name}
        email={account.email}
        status={account.status}
      />
    </div>
  );
}
