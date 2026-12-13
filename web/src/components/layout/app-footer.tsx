import { useQuery } from '@tanstack/react-query';

import { PrivacyLink } from '@/components/privacy/privacy-link';
import { apiKey } from '@/platform/api/api-keys';
import { fetchJson } from '@/platform/api/fetch-json';
import { QUERY_OPTIONS } from '@/platform/api/query-options';

interface VersionBody {
  version: string;
}

const VERSION_QUERY = {
  queryKey: apiKey('/api/version'),
  queryFn: () => fetchJson<VersionBody>('/api/version'),
  // A build's version never changes while it runs; ask once.
  staleTime: 60 * 60 * 1000,
  retry: false,
};

/**
 * Ends every page in the normal flow, so it sits at the bottom of a short page
 * and under the content of a long one and never covers anything. The version
 * comes from the API (the git tag injected at build time), never from a
 * build-time constant of the SPA.
 */
export function AppFooter() {
  const { data } = useQuery({ ...QUERY_OPTIONS, ...VERSION_QUERY });

  return (
    <footer className="print:hidden relative z-10 flex min-h-11 items-center justify-between gap-4 px-4 pb-[env(safe-area-inset-bottom)] text-xs sm:px-6">
      <p className="text-muted-foreground/60">
        {data ? `v${data.version}` : ''}
      </p>
      <PrivacyLink />
    </footer>
  );
}
