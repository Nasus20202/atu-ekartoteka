import { describe, expect, it, vi } from 'vitest';

import { createUnauthorizedHandler } from '@/platform/guards/unauthorized-handler';

const signOut = vi.hoisted(() => vi.fn());
vi.mock('@/platform/session/actions', () => ({ signOut }));

describe('createUnauthorizedHandler', () => {
  it('signs out and opens the login page', async () => {
    const navigate = vi.fn().mockResolvedValue(undefined);

    await createUnauthorizedHandler(navigate)();

    expect(signOut).toHaveBeenCalledWith();
    expect(navigate).toHaveBeenCalledWith('/login', { replace: true });
  });
});
