import { act, renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { useCreateUserForm } from '@/components/users/use-create-user-form';
import { AccountStatus, UserRole } from '@/lib/auth/types/account';

describe('useCreateUserForm', () => {
  it('passes the validated account data to the submit handler', async () => {
    const onSubmit = vi.fn();
    const { result } = renderHook(() => useCreateUserForm(onSubmit));

    act(() => {
      result.current.setFieldValue('email', 'jan@example.com');
      result.current.setFieldValue('password', 'secret');
    });
    await act(() => result.current.handleSubmit());

    expect(onSubmit).toHaveBeenCalledWith({
      email: 'jan@example.com',
      password: 'secret',
      name: '',
      role: UserRole.TENANT,
      status: AccountStatus.PENDING,
    });
  });

  it('keeps the submit handler idle while the account data is incomplete', async () => {
    const onSubmit = vi.fn();
    const { result } = renderHook(() => useCreateUserForm(onSubmit));

    act(() => result.current.setFieldValue('email', 'jan@example.com'));
    await act(() => result.current.handleSubmit());

    expect(onSubmit).not.toHaveBeenCalled();
  });
});
