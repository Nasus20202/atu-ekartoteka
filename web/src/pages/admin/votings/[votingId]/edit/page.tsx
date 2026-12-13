import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';
import { AdminVotingFormSection } from '@/components/votings/admin-voting-form-section';
import { useParams } from '@/platform/router/hooks';

export default function EditVotingPage() {
  const { votingId } = useParams<{ votingId: string }>();

  return (
    <Page maxWidth="4xl">
      <PageHeader title="Edycja głosowania" />
      <Suspense fallback={<FormCardSkeleton />}>
        <AdminVotingFormSection votingId={votingId} />
      </Suspense>
    </Page>
  );
}
