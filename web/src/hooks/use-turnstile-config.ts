import { useQuery } from '@tanstack/react-query';

import type { TurnstileConfig } from '@/lib/auth/types/turnstile';
import { fetchJson, QUERY_OPTIONS } from '@/platform/api';

const TURNSTILE_CONFIG_URL = '/api/config/turnstile';
const DISABLED_TURNSTILE: TurnstileConfig = { siteKey: null, enabled: false };

/** Loads the Turnstile config; null while loading, disabled on failure. */
export function useTurnstileConfig(): TurnstileConfig | null {
  const { data, error } = useQuery<TurnstileConfig>({
    queryKey: [TURNSTILE_CONFIG_URL],
    queryFn: () => fetchJson<TurnstileConfig>(TURNSTILE_CONFIG_URL),
    // A cached config is not requested again; an uncached one still loads.
    ...QUERY_OPTIONS,
    staleTime: Infinity,
    gcTime: Infinity,
  });

  return data ?? (error ? DISABLED_TURNSTILE : null);
}
