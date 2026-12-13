import type { QueryClient } from '@tanstack/react-query';

import { apiQueryOptions } from '@/platform/api/api-query';

/**
 * Warms the reads of a page through the query cache, before the page renders:
 * a read already cached costs nothing, and a failed one is left to the section
 * that shows it, which decides what the failure means.
 */
export async function warmReads(
  queryClient: QueryClient,
  paths: readonly string[]
): Promise<void> {
  await Promise.all(
    paths.map((path) =>
      queryClient.ensureQueryData(apiQueryOptions(path)).catch(() => undefined)
    )
  );
}
