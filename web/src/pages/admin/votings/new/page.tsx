import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';
import { AdminVotingFormSection } from '@/components/votings/admin-voting-form-section';

export default function NewVotingPage() {
  return (
    <Page maxWidth="4xl">
      <PageHeader title="Nowe głosowanie" />
      <Suspense fallback={<FormCardSkeleton />}>
        <AdminVotingFormSection />
      </Suspense>
    </Page>
  );
}
