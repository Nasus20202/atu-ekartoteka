import { useQuery } from '@tanstack/react-query';

import { fetchJson, QUERY_OPTIONS } from '@/platform/api';

const GOOGLE_CONFIG_URL = '/api/config/google';

interface GoogleConfig {
  enabled: boolean;
}

/**
 * Whether Google sign-in is configured; null while loading and false on
 * failure, so callers can reserve the OAuth slot until the answer is known.
 */
export function useGoogleSignInEnabled(): boolean | null {
  const { data, error } = useQuery<GoogleConfig>({
    queryKey: [GOOGLE_CONFIG_URL],
    queryFn: () => fetchJson<GoogleConfig>(GOOGLE_CONFIG_URL),
    ...QUERY_OPTIONS,
  });

  if (data) return data.enabled;
  return error ? false : null;
}
