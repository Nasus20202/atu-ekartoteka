import { Plus } from 'lucide-react';
import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { Button } from '@/components/ui/button';
import { AdminVotingsList } from '@/components/votings/admin-votings-list';
import { AdminVotingsSkeleton } from '@/components/votings/admin-votings-skeleton';
import {
  LIST_VIEW_STORAGE_KEYS,
  useListViewMode,
} from '@/hooks/use-list-view-mode';
import { VOTING_PATHS } from '@/lib/voting/rules/voting-constants';
import { Link } from '@/platform/router';

export default function AdminVotingsPage() {
  const [viewMode] = useListViewMode(LIST_VIEW_STORAGE_KEYS.votings);

  return (
    <Page maxWidth="7xl">
      <PageHeader
        title="Głosowania"
        description="Głosowania właścicieli lokali w poszczególnych wspólnotach"
        showBackButton={false}
        action={
          <Button asChild>
            <Link href={`${VOTING_PATHS.admin}/new`}>
              <Plus />
              Nowe głosowanie
            </Link>
          </Button>
        }
      />
      <Suspense fallback={<AdminVotingsSkeleton mode={viewMode} />}>
        <AdminVotingsList />
      </Suspense>
    </Page>
  );
}
