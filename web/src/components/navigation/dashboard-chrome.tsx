import { EmailVerificationBanner } from '@/components/account/email-verification-banner';
import { OrphanedSessionSignOut } from '@/components/account/orphaned-session-sign-out';
import { DashboardNavbar } from '@/components/navigation/dashboard-navbar';
import { DashboardNavbarSkeleton } from '@/components/navigation/dashboard-navbar-skeleton';
import { useAwaitingVotings } from '@/components/navigation/use-awaiting-votings';
import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import { isApprovedAdmin } from '@/lib/auth/rules/admin-access';
import { useAccount } from '@/platform/guards/use-account';

/**
 * The navbar and the verification banner of the tenant area. A session whose
 * account is gone is signed out; a failed account read still shows the
 * navigation, without the admin link, the badge or the banner.
 */
export function DashboardChrome() {
  const { account, error } = useAccount();
  const approved = isApprovedAccount(account ?? null);
  const awaiting = useAwaitingVotings(approved);

  if ((account === undefined && !error) || !awaiting.settled) {
    return <DashboardNavbarSkeleton />;
  }
  if (account === null) {
    return <OrphanedSessionSignOut />;
  }

  return (
    <>
      <DashboardNavbar
        mode="dashboard"
        isAdmin={isApprovedAdmin(account ?? null)}
        pendingVotings={approved ? awaiting.count : undefined}
      />
      <EmailVerificationBanner emailVerified={account?.emailVerified ?? true} />
    </>
  );
}
