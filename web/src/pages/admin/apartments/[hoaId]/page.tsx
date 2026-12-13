import { Suspense } from 'react';

import { HoaApartmentsSkeleton } from '@/components/apartments/apartment-list-skeleton';
import { HoaApartmentsSection } from '@/components/apartments/hoa-apartments-section';
import { Page } from '@/components/layout/page';
import { useParams } from '@/platform/router/hooks';

export default function HoaApartmentsPage() {
  const { hoaId } = useParams<{ hoaId: string }>();

  return (
    <Page maxWidth="7xl">
      <Suspense fallback={<HoaApartmentsSkeleton />}>
        <HoaApartmentsSection hoaId={hoaId} />
      </Suspense>
    </Page>
  );
}
