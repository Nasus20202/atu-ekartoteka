import { useCallback, useState } from 'react';

import { useRouter } from '@/platform/router';
import { signOut } from '@/platform/session';

const LOGIN_PATH = '/login';

export function useLogout() {
  const router = useRouter();
  const [pending, setPending] = useState(false);

  const logout = useCallback(async () => {
    setPending(true);
    try {
      await signOut();
      router.replace(LOGIN_PATH);
    } finally {
      setPending(false);
    }
  }, [router]);

  return { logout, pending } as const;
}
