import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { CreateUserDialog } from '@/components/users/create-user-dialog';
import { CREDENTIALS_REQUIRED_MESSAGE } from '@/lib/auth/rules/credential-validation';
import { AccountStatus, UserRole } from '@/lib/auth/types/account';

function renderDialog(
  overrides: { onCancel?: () => void; onSubmit?: () => void } = {}
) {
  const onCancel = overrides.onCancel ?? vi.fn();
  const onSubmit = overrides.onSubmit ?? vi.fn();
  render(
    <CreateUserDialog
      actionLoading={false}
      onCancel={onCancel}
      onSubmit={onSubmit}
      open
    />
  );
  return { onCancel, onSubmit };
}

describe('CreateUserDialog', () => {
  it('renders nothing when closed', () => {
    const { container } = render(
      <CreateUserDialog
        actionLoading={false}
        onCancel={() => {}}
        onSubmit={() => {}}
        open={false}
      />
    );

    expect(container.firstChild).toBeNull();
  });

  it('shows the required credentials and does not submit an empty form', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.click(screen.getByRole('button', { name: /utwórz/i }));

    expect(
      await screen.findAllByText(CREDENTIALS_REQUIRED_MESSAGE)
    ).toHaveLength(2);
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('submits the typed account data', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.type(screen.getByLabelText(/email/i), 'jan@example.com');
    await user.type(screen.getByLabelText(/hasło/i), 'secret');
    await user.type(screen.getByLabelText(/imię i nazwisko/i), 'Jan Kowalski');
    await user.click(screen.getByRole('button', { name: /utwórz/i }));

    await waitFor(() =>
      expect(onSubmit).toHaveBeenCalledWith({
        email: 'jan@example.com',
        password: 'secret',
        name: 'Jan Kowalski',
        role: UserRole.TENANT,
        status: AccountStatus.PENDING,
      })
    );
  });

  it('submits the role and status picked in the selects', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.type(screen.getByLabelText(/email/i), 'jan@example.com');
    await user.type(screen.getByLabelText(/hasło/i), 'secret');
    await user.click(screen.getByRole('button', { name: /rola/i }));
    await user.click(
      screen.getByRole('menuitemradio', { name: 'Administrator' })
    );
    await user.click(screen.getByRole('button', { name: /status/i }));
    await user.click(screen.getByRole('menuitemradio', { name: 'Odrzucony' }));
    await user.click(screen.getByRole('button', { name: /utwórz/i }));

    await waitFor(() =>
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({
          role: UserRole.ADMIN,
          status: AccountStatus.REJECTED,
        })
      )
    );
  });

  it('cancels with the cancel button', async () => {
    const user = userEvent.setup();
    const { onCancel } = renderDialog();

    await user.click(screen.getByRole('button', { name: /anuluj/i }));

    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it('cancels when the dialog is dismissed with the close button', async () => {
    const user = userEvent.setup();
    const { onCancel } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Zamknij okno' }));

    expect(onCancel).toHaveBeenCalledTimes(1);
  });
});
