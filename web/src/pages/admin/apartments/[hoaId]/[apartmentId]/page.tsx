import { Suspense } from 'react';

import { ApartmentDetailsSection } from '@/components/apartments/apartment-details-section';
import { ApartmentDetailsSkeleton } from '@/components/apartments/apartment-list-skeleton';
import { Page } from '@/components/layout/page';

export default function ApartmentDetailsPage() {
  return (
    <Page maxWidth="6xl">
      <Suspense fallback={<ApartmentDetailsSkeleton />}>
        <ApartmentDetailsSection />
      </Suspense>
    </Page>
  );
}
