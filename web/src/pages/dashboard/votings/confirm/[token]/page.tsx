import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { VoteConfirmationLoader } from '@/pages/dashboard/votings/confirm/[token]/vote-confirmation-loader';
import { useParams } from '@/platform/router/hooks';

export default function ConfirmVotePage() {
  const { token } = useParams<{ token: string }>();

  return (
    <Page maxWidth="4xl">
      <PageHeader title="Potwierdź głos" />
      <Suspense fallback={<CardListSkeleton cards={1} rows={3} />}>
        <VoteConfirmationLoader token={token} />
      </Suspense>
    </Page>
  );
}
