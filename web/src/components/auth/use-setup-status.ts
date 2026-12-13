import { useQuery } from '@tanstack/react-query';

import { fetchJson, QUERY_OPTIONS } from '@/platform/api';

const SETUP_CHECK_URL = '/api/setup/check';

/** Whether the app still needs its first admin account. */
export function useSetupStatus() {
  const { data, isLoading } = useQuery<{ needsSetup: boolean }>({
    queryKey: [SETUP_CHECK_URL],
    queryFn: () => fetchJson<{ needsSetup: boolean }>(SETUP_CHECK_URL),
    ...QUERY_OPTIONS,
  });

  return { isFirstAdmin: data?.needsSetup ?? false, checkingSetup: isLoading };
}
