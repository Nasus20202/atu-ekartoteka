import type { Metadata } from 'next';

import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { LicenseNotices } from '@/components/licenses/license-notices';
import { ThirdPartyLicenses } from '@/components/licenses/third-party-licenses';
import { PAGE_TITLES } from '@/lib/shared/document-title';

export const metadata: Metadata = { title: PAGE_TITLES.licenses };

export default function LicensesPage() {
  return (
    <Page maxWidth="2xl">
      <PageHeader
        title="Licencje"
        description="Informacje o prawach autorskich i licencjach oprogramowania"
      />
      <div className="space-y-8">
        <LicenseNotices />
        <ThirdPartyLicenses />
      </div>
    </Page>
  );
}
