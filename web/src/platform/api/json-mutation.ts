import { invalidateApiQueries } from '@/platform/api/api-keys';
import { translateApiError } from '@/platform/api/error-messages';

const JSON_HEADERS = { 'Content-Type': 'application/json' } as const;

/**
 * Mutation function for `useMutation`: POSTs the argument as JSON to `url`
 * and resolves with the parsed body. A non-2xx response throws the server's
 * `error` message, or `fallbackError` when the body has none.
 */
export function jsonPoster<TBody, TResult>(url: string, fallbackError: string) {
  return async (arg: TBody): Promise<TResult> => {
    const response = await fetch(url, {
      method: 'POST',
      headers: JSON_HEADERS,
      body: JSON.stringify(arg),
    });
    const data = await response.json();

    if (!response.ok) {
      const message = data.message ?? data.error;
      throw new Error(message ? translateApiError(message) : fallbackError);
    }

    await invalidateApiQueries(url);
    return data;
  };
}
