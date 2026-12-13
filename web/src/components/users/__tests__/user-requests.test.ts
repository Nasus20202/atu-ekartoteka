import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  createUserRequest,
  updateUserRequest,
} from '@/components/users/user-requests';
import { AccountStatus, UserRole } from '@/lib/auth/types/account';

const actionMock = vi.hoisted(() => ({
  updateUserStatus: vi.fn(),
  createUser: vi.fn(),
}));
const CREATE_USER_FAILED_MESSAGE = 'Nie udało się utworzyć użytkownika';
const UPDATE_USER_FAILED_MESSAGE = 'Nie udało się zaktualizować użytkownika';

vi.mock('@/mutations/users/users', () => actionMock);

const newUser = {
  email: 'a@b.pl',
  password: 'Secret123',
  name: 'Jan',
  role: UserRole.TENANT,
  status: AccountStatus.APPROVED,
};

describe('user requests', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('updates the user and resolves null on success', async () => {
    actionMock.updateUserStatus.mockResolvedValue({ ok: true, data: {} });
    const payload = { userId: 'u1', status: AccountStatus.APPROVED };

    await expect(updateUserRequest(payload)).resolves.toBeNull();
    expect(actionMock.updateUserStatus).toHaveBeenCalledWith(payload);
  });

  it('creates the user and resolves null on success', async () => {
    actionMock.createUser.mockResolvedValue({ ok: true, data: {} });

    await expect(createUserRequest(newUser)).resolves.toBeNull();
    expect(actionMock.createUser).toHaveBeenCalledWith(newUser);
  });

  it('returns the action error or a fallback', async () => {
    actionMock.createUser.mockResolvedValueOnce({
      ok: false,
      error: 'Brak uprawnień',
      code: 'forbidden',
    });
    await expect(createUserRequest(newUser)).resolves.toBe('Brak uprawnień');

    actionMock.createUser.mockResolvedValueOnce({
      ok: false,
      error: '',
      code: 'failed',
    });
    await expect(createUserRequest(newUser)).resolves.toBe(
      CREATE_USER_FAILED_MESSAGE
    );
  });

  it('returns the fallback when the action throws', async () => {
    actionMock.updateUserStatus.mockRejectedValue(new Error('offline'));

    await expect(
      updateUserRequest({ userId: 'u1', status: AccountStatus.REJECTED })
    ).resolves.toBe(UPDATE_USER_FAILED_MESSAGE);
  });
});
