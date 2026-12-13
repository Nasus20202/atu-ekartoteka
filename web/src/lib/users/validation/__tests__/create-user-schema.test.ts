import { describe, expect, it } from 'vitest';

import { CREDENTIALS_REQUIRED_MESSAGE } from '@/lib/auth/rules/credential-validation';
import { AccountStatus, UserRole } from '@/lib/auth/types/account';
import { createUserSchema } from '@/lib/users/validation/create-user-schema';

const valid = {
  email: 'jan@example.com',
  password: 'secret-123',
  name: '',
  role: UserRole.TENANT,
  status: AccountStatus.PENDING,
};

describe('createUserSchema', () => {
  it('accepts an account with credentials and an optional name', () => {
    expect(createUserSchema.safeParse(valid).success).toBe(true);
  });

  it.each(['email', 'password'] as const)('requires %s', (field) => {
    const result = createUserSchema.safeParse({ ...valid, [field]: '' });

    expect(result.success).toBe(false);
    expect(result.error?.issues[0]).toMatchObject({
      path: [field],
      message: CREDENTIALS_REQUIRED_MESSAGE,
    });
  });

  it('rejects an unknown role or status', () => {
    expect(
      createUserSchema.safeParse({ ...valid, role: 'superuser' }).success
    ).toBe(false);
    expect(
      createUserSchema.safeParse({ ...valid, status: 'deleted' }).success
    ).toBe(false);
  });
});
