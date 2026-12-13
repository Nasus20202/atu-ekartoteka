import { REVEAL_CLASS } from '@/components/layout/reveal';
import { SettingsContent } from '@/components/settings/settings-content';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';
import type { AppSettingsValues } from '@/lib/settings/app-settings-dto';
import { DEFAULT_TENANT_HISTORY_YEARS_BACK } from '@/lib/settings/rules/constants';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';
const SETTINGS_PATH = '/api/admin/settings';

/** Stored values, so the form always starts from the database. */
export function SettingsSection() {
  const { data, error, isLoading } =
    useApiData<AppSettingsValues>(SETTINGS_PATH);

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (isLoading || !data) {
    return <FormCardSkeleton />;
  }

  return (
    <div className={REVEAL_CLASS}>
      <SettingsContent
        initialYearsBack={
          data.tenantHistoryYearsBack ?? DEFAULT_TENANT_HISTORY_YEARS_BACK
        }
        initialPrivacyPolicy={data.privacyPolicy ?? null}
      />
    </div>
  );
}
