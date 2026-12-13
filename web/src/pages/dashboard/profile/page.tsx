import { Suspense } from 'react';

import { ProfileContent } from '@/components/account/profile-content';
import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';

export default function ProfilePage() {
  return (
    <Page maxWidth="2xl">
      <PageHeader
        title="Profil"
        description="Zarządzaj swoimi danymi osobowymi"
      />
      <Suspense fallback={<FormCardSkeleton />}>
        <ProfileContent />
      </Suspense>
    </Page>
  );
}
