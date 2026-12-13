import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { AdminUsersSection } from '@/components/users/admin-users-section';
import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';

const FIRST_PAGE_PATH = '/api/admin/users?status=PENDING&page=1';

const mocks = vi.hoisted(() => ({ content: vi.fn() }));

vi.mock('@/components/users/admin-users-content', () => ({
  AdminUsersContent: (props: unknown) => {
    mocks.content(props);
    return <div>users</div>;
  },
}));

async function show(
  routes: Record<string, { body: unknown; status?: number }>
) {
  const fetchMock = mockApiFetch(routes);
  await renderRouted(<AdminUsersSection />, {
    path: '/admin/users',
    address: '/admin/users',
    routes: {
      '/dashboard': <div>dashboard</div>,
    },
  });
  return fetchMock;
}

describe('AdminUsersSection', () => {
  beforeEach(() => vi.clearAllMocks());

  it('loads the first page of pending tenants', async () => {
    const fetchMock = await show({
      [FIRST_PAGE_PATH]: {
        body: {
          users: [{ id: 'u1' }],
          pagination: { page: 1, limit: 50, total: 7, totalPages: 1 },
        },
      },
    });

    expect(await screen.findByText('users')).toBeInTheDocument();
    expect(fetchMock.mock.calls.some(([url]) => url === FIRST_PAGE_PATH)).toBe(
      true
    );
    expect(mocks.content).toHaveBeenCalledWith({
      initialPage: { items: [{ id: 'u1' }], page: 1, totalPages: 1, total: 7 },
      initialViewMode: expect.any(String),
    });
  });

  it('redirects to the dashboard when the API refuses', async () => {
    await show({
      [FIRST_PAGE_PATH]: { body: { error: 'Forbidden' }, status: 403 },
    });

    expect(await screen.findByText('dashboard')).toBeInTheDocument();
  });
});
