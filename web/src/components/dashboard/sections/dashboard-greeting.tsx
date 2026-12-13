import { OrphanedSessionSignOut } from '@/components/account/orphaned-session-sign-out';
import { GreetingSkeleton } from '@/components/dashboard/skeletons/greeting-skeleton';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { cn } from '@/lib/shared/utils';
import { useAccount } from '@/platform/guards/use-account';

export function DashboardGreeting() {
  const { account, error, isLoading } = useAccount();

  if (error) throw error;
  if (isLoading || account === undefined) return <GreetingSkeleton />;
  if (!account) return <OrphanedSessionSignOut />;

  return (
    <h1 className={cn('mb-6 text-3xl font-bold', REVEAL_CLASS)}>
      Witaj{account.name ? `, ${account.name}` : ''}!
    </h1>
  );
}
