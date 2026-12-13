import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import AdminUsersPage from '@/pages/admin/users/page';

vi.mock('@/components/users/admin-users-content', () => ({
  AdminUsersContent: () => <div>users-loaded</div>,
}));

describe('AdminUsersPage', () => {
  it('renders the users when they are ready', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        String(url).startsWith('/api/admin/users')
          ? new Response(
              JSON.stringify({
                users: [],
                pagination: { page: 1, limit: 50, total: 0, totalPages: 0 },
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } }
            )
          : new Response(JSON.stringify({ error: 'Nie znaleziono' }), {
              status: 404,
              headers: { 'Content-Type': 'application/json' },
            })
      )
    );
    await renderRouted(<AdminUsersPage />, { path: '/admin/users' });

    expect(await screen.findByText('users-loaded')).toBeInTheDocument();
    vi.unstubAllGlobals();
  });

  it('shows a skeleton while the users load', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise<Response>(() => {}))
    );
    await renderRouted(<AdminUsersPage />, { path: '/admin/users' });

    expect(screen.queryByText('users-loaded')).not.toBeInTheDocument();
    expect(screen.getByTestId('users-page-skeleton')).toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
