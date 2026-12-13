import { Page } from '@/components/layout/page';
import { PageHeader } from '@/components/layout/page-header';
import { SettingsSection } from '@/components/settings/settings-section';

export default function SettingsPage() {
  return (
    <Page maxWidth="4xl">
      <PageHeader title="Ustawienia" showBackButton={false} />
      <SettingsSection />
    </Page>
  );
}
