import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { AdminVotingDetail } from '@/components/votings/admin-voting-detail';
import { useParams } from '@/platform/router/hooks';

export default function AdminVotingPage() {
  const { votingId } = useParams<{ votingId: string }>();

  return (
    <Page maxWidth="6xl">
      <PageHeader title="Głosowanie" />
      <Suspense fallback={<CardListSkeleton cards={2} rows={3} />}>
        <AdminVotingDetail votingId={votingId} />
      </Suspense>
    </Page>
  );
}
