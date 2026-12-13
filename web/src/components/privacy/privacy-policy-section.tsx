import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PolicyText } from '@/components/privacy/policy-text';
import { PolicyToolbar } from '@/components/privacy/policy-toolbar';
import { Skeleton } from '@/components/ui/skeleton';
import type { PrivacyPolicyDto } from '@/lib/settings/app-settings-dto';
import { useApiData } from '@/pages/dashboard/use-api-data';

const NOT_PUBLISHED_MESSAGE =
  'Polityka prywatności nie została jeszcze opublikowana.';

const PRIVACY_PATH = '/api/privacy';

type PrivacyResponse = string | PrivacyPolicyDto | { policy?: string | null };

function policyOf(data: PrivacyResponse | undefined): string | null {
  if (!data) return null;
  if (typeof data === 'string') return data || null;
  if ('privacyPolicy' in data) return data.privacyPolicy;
  return data.policy ?? null;
}

function PolicyFallback() {
  return (
    <div className="space-y-4" aria-hidden="true">
      <Skeleton className="h-8 w-2/3" />
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-5/6" />
    </div>
  );
}

/** Public: shows the saved policy, or a notice, never the built-in template. */
export function PrivacyPolicySection() {
  const { data, error, isLoading } = useApiData<PrivacyResponse>(PRIVACY_PATH);

  if (error) {
    throw error;
  }
  if (isLoading) {
    return <PolicyFallback />;
  }

  const policy = policyOf(data);

  return (
    <div className={REVEAL_CLASS}>
      <PolicyToolbar canPrint={Boolean(policy)} />
      {policy ? (
        <PolicyText text={policy} />
      ) : (
        <p className="text-muted-foreground">{NOT_PUBLISHED_MESSAGE}</p>
      )}
    </div>
  );
}
