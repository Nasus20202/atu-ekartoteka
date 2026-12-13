import { Suspense } from 'react';

import { ApartmentChargesContent } from '@/components/charges/apartment-charges-content';
import { ApartmentChargesHeader } from '@/components/charges/apartment-charges-header';
import { Page } from '@/components/layout/page';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { PageHeaderSkeleton } from '@/components/skeletons/page-header-skeleton';

export default function ApartmentChargesPage() {
  return (
    <Page maxWidth="4xl">
      <Suspense fallback={<PageHeaderSkeleton />}>
        <ApartmentChargesHeader />
      </Suspense>
      <Suspense fallback={<CardListSkeleton cards={1} />}>
        <ApartmentChargesContent />
      </Suspense>
    </Page>
  );
}
