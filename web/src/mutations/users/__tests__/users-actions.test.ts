import { beforeEach, describe, expect, it, vi } from 'vitest';

import { AccountStatus, UserRole } from '@/lib/auth/types/account';
import {
  bulkAssignAccounts,
  bulkCreateAccounts,
} from '@/mutations/users/bulk-users';
import { createUser, updateUserStatus } from '@/mutations/users/users';

function respond(status: number, body: unknown) {
  vi.mocked(fetch).mockResolvedValue(
    new Response(JSON.stringify(body), { status })
  );
}

describe('admin user actions', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('creates a user with POST /api/admin/users', async () => {
    respond(200, { id: 'u1' });
    const input = {
      email: 'a@b.pl',
      password: 'Secret123',
      name: 'Jan',
      role: UserRole.TENANT,
      status: AccountStatus.PENDING,
    };

    await expect(createUser(input)).resolves.toEqual({
      ok: true,
      data: { id: 'u1' },
    });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/users');
    expect(request.method).toBe('POST');
    expect(await request.clone().text()).toBe(JSON.stringify(input));
  });

  it('updates the status with PATCH /api/admin/users', async () => {
    respond(200, { user: { id: 'u1' } });
    const input = {
      userId: 'u1',
      status: AccountStatus.APPROVED,
      apartmentIds: ['a1'],
    };

    await expect(updateUserStatus(input)).resolves.toEqual({
      ok: true,
      data: { user: { id: 'u1' } },
    });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/users');
    expect(request.method).toBe('PATCH');
    expect(await request.clone().text()).toBe(JSON.stringify(input));
  });

  it('translates an English refusal instead of rejecting', async () => {
    respond(400, { message: 'Invalid status', code: 'invalid' });

    await expect(
      updateUserStatus({ userId: 'u1', status: AccountStatus.PENDING })
    ).resolves.toEqual({
      ok: false,
      error: 'Nieprawidłowy status',
      code: 'invalid',
    });
  });

  it('bulk-creates accounts', async () => {
    respond(200, { created: 2, skipped: 1, errors: 0, emailFailed: 0 });

    await expect(
      bulkCreateAccounts({ apartmentIds: ['a1', 'a2'] })
    ).resolves.toEqual({
      ok: true,
      data: { created: 2, skipped: 1, errors: 0, emailFailed: 0 },
    });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/users/bulk-create');
    expect(request.method).toBe('POST');
    expect(await request.clone().text()).toBe(
      JSON.stringify({ apartmentIds: ['a1', 'a2'] })
    );
  });

  it('bulk-assigns accounts', async () => {
    respond(200, { assigned: 3, skipped: 0, errors: 0 });

    await expect(bulkAssignAccounts({ apartmentIds: ['a1'] })).resolves.toEqual(
      {
        ok: true,
        data: { assigned: 3, skipped: 0, errors: 0 },
      }
    );
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/users/bulk-assign');
    expect(request.method).toBe('POST');
    expect(await request.clone().text()).toBe(
      JSON.stringify({ apartmentIds: ['a1'] })
    );
  });
});
