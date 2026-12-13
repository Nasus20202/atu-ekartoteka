import { Suspense } from 'react';

import { Page } from '@/components/layout/page';
import { SettlementsSkeleton } from '@/components/settlements/settlements-skeleton';
import { TenantSettlementsSection } from '@/components/settlements/tenant-settlements-section';

export default function ApartmentSettlementsPage() {
  return (
    <Page>
      <Suspense fallback={<SettlementsSkeleton />}>
        <TenantSettlementsSection />
      </Suspense>
    </Page>
  );
}
