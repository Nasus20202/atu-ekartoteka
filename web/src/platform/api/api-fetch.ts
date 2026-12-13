import { ApiError, HTTP_STATUS } from '@/platform/api/api-error';
import { handleUnauthorized } from '@/platform/api/unauthorized';

/**
 * Fetcher of `useApi`: the parsed JSON body, or an `ApiError`. A read refused
 * with 401 first sends the user to the login page,
 * so the error is thrown only after the page that asked is gone.
 */
export async function apiFetch<T>(path: string): Promise<T> {
  const response = await fetch(path, {
    headers: { Accept: 'application/json' },
  });

  if (response.status === HTTP_STATUS.unauthorized) {
    await handleUnauthorized();
  }
  if (!response.ok) {
    throw new ApiError(path, response.status);
  }

  return response.json();
}
