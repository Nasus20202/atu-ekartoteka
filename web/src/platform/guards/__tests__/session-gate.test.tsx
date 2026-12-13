import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import {
  renderAppAt,
  setSession,
} from '@/platform/guards/__tests__/guard-fixtures';
vi.mock('@/platform/session/session-provider', () => ({
  useSession: vi.fn(),
}));
vi.mock('@/platform/guards/read-session', () => ({
  readSession: vi.fn(),
}));

describe('SessionGate', () => {
  it('holds a user who must change the password on the allowed pages', async () => {
    setSession('authenticated', true);
    const { router } = await renderAppAt('/dashboard');

    expect(router.state.location.pathname).toBe('/change-password');
  });

  it('closes the change page to a user who does not have to', async () => {
    setSession('authenticated', false);
    const { router } = await renderAppAt('/change-password');

    expect(router.state.location.pathname).toBe('/dashboard');
  });

  it('shows an allowed page to a user who must change the password', async () => {
    setSession('authenticated', true);
    await renderAppAt('/privacy');

    expect(screen.getByText('strona')).toBeInTheDocument();
  });
});
