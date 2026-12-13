import { clearApiData } from '@/platform/api/api-keys';
import { signOut } from '@/platform/session/actions';

const LOGIN_PATH = '/login';

/**
 * What a read refused with 401 leads to: the session is no longer valid
 * (expired, or its user was removed), so it is cleared and the login page is
 * opened, as the dashboard did for an orphaned session.
 */
export function createUnauthorizedHandler(
  navigate: (path: string, options: { replace: boolean }) => Promise<void>
) {
  return async () => {
    await signOut();
    await clearApiData();
    await navigate(LOGIN_PATH, { replace: true });
  };
}
