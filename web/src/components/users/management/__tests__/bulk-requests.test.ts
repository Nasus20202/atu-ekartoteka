import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  formatBulkResult,
  runBulkOperation,
} from '@/components/users/management/bulk-requests';

const actionMock = vi.hoisted(() => ({
  bulkCreateAccounts: vi.fn(),
  bulkAssignAccounts: vi.fn(),
}));

vi.mock('@/mutations/users/bulk-users', () => actionMock);

describe('bulk requests', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('runs the create action with the selected apartments', async () => {
    const result = { created: 2, skipped: 0, errors: 0 };
    actionMock.bulkCreateAccounts.mockResolvedValue({
      ok: true,
      data: result,
    });

    await expect(runBulkOperation('create', ['a', 'b'])).resolves.toEqual({
      data: result,
    });
    expect(actionMock.bulkCreateAccounts).toHaveBeenCalledWith({
      apartmentIds: ['a', 'b'],
    });
  });

  it('runs the assign action with the selected apartments', async () => {
    const result = { assigned: 1, skipped: 0, errors: 0 };
    actionMock.bulkAssignAccounts.mockResolvedValue({
      ok: true,
      data: result,
    });

    await expect(runBulkOperation('assign', ['a'])).resolves.toEqual({
      data: result,
    });
    expect(actionMock.bulkAssignAccounts).toHaveBeenCalledWith({
      apartmentIds: ['a'],
    });
  });

  it('returns the action error, or the operation message without one', async () => {
    actionMock.bulkAssignAccounts.mockResolvedValueOnce({
      ok: false,
      error: 'Wybierz co najmniej jedno mieszkanie',
      code: 'invalid',
    });
    await expect(runBulkOperation('assign', [])).resolves.toEqual({
      error: 'Wybierz co najmniej jedno mieszkanie',
    });

    actionMock.bulkAssignAccounts.mockResolvedValueOnce({
      ok: false,
      error: '',
      code: 'failed',
    });
    await expect(runBulkOperation('assign', ['a'])).resolves.toEqual({
      error: 'Wystąpił błąd podczas przypisywania kont',
    });

    actionMock.bulkCreateAccounts.mockRejectedValueOnce(new Error('offline'));
    await expect(runBulkOperation('create', ['a'])).resolves.toEqual({
      error: 'Wystąpił błąd podczas tworzenia kont',
    });
  });
});

describe('formatBulkResult', () => {
  it('summarises created accounts with errors', () => {
    expect(
      formatBulkResult('create', { created: 3, skipped: 1, errors: 2 })
    ).toBe('Utworzono 3 kont. Pominięto 1. Błędy: 2.');
  });

  it('summarises assignments and defaults missing counts to zero', () => {
    expect(
      formatBulkResult('create', {
        created: 3,
        skipped: 0,
        errors: 0,
        emailFailed: 2,
      })
    ).toContain('Nie wysłano e-maili aktywacyjnych: 2');
    expect(formatBulkResult('assign', { skipped: 0, errors: 0 })).toBe(
      'Przypisano 0 mieszkań. Pominięto 0.'
    );
    expect(formatBulkResult('create', { skipped: 0, errors: 0 })).toBe(
      'Utworzono 0 kont. Pominięto 0.'
    );
    expect(
      formatBulkResult('assign', { assigned: 4, skipped: 0, errors: 0 })
    ).toBe('Przypisano 4 mieszkań. Pominięto 0.');
  });
});
