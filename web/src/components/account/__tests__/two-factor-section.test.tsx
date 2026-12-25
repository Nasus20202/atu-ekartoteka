import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { TwoFactorSection } from '@/components/account/two-factor-section';
import {
  confirmTotp,
  disableTotp,
  regenerateRecoveryCodes,
  setupTotp,
} from '@/mutations/account/totp';

vi.mock('@/mutations/account/totp', () => ({
  setupTotp: vi.fn(),
  confirmTotp: vi.fn(),
  disableTotp: vi.fn(),
  regenerateRecoveryCodes: vi.fn(),
}));

// input-otp calls document.elementFromPoint for pointer handling, which jsdom
// does not implement.
document.elementFromPoint = vi.fn(() => null);

const SETUP_DATA = {
  secret: 'JBSWY3DPEHPK3PXP',
  provisioningUri:
    'otpauth://totp/ATU%20Ekartoteka:user@example.com?secret=JBSWY3DPEHPK3PXP&issuer=ATU%20Ekartoteka',
  recoveryCodes: ['ABCD-EFGH-IJKL', 'MNOP-QRST-UVWX'],
};

const RECOVERY_CODES = ['AAAA-BBBB-CCCC', 'DDDD-EEEE-FFFF'];

function renderSection(totpStatus: 'DISABLED' | 'PENDING' | 'ENABLED') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <TwoFactorSection totpStatus={totpStatus} />
    </QueryClientProvider>
  );
}

const otpInput = () =>
  document.querySelector('input[autocomplete="one-time-code"]')!;

async function typeCode(code: string) {
  await userEvent.type(otpInput(), code);
}

describe('TwoFactorSection', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('offers enrollment when 2FA is disabled', () => {
    renderSection('DISABLED');

    expect(
      screen.getByText('Dodaj dodatkową warstwę ochrony do swojego konta.')
    ).toBeInTheDocument();
    expect(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    ).toBeEnabled();
  });

  it('offers enrollment when 2FA setup is pending', () => {
    renderSection('PENDING');

    expect(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    ).toBeInTheDocument();
  });

  it('offers disable and recovery code regeneration when 2FA is enabled', () => {
    renderSection('ENABLED');

    expect(
      screen.getByText(
        'Twoje konto jest chronione kodem z aplikacji uwierzytelniającej.'
      )
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Wyłącz 2FA' })).toBeEnabled();
    expect(
      screen.getByRole('button', { name: 'Nowe kody odzyskiwania' })
    ).toBeEnabled();
  });

  it('lets the long enrollment label wrap instead of overflowing', () => {
    renderSection('DISABLED');

    const button = screen.getByRole('button', {
      name: 'Włącz uwierzytelnianie dwuskładnikowe',
    });
    expect(button.className).toContain('whitespace-normal');
    expect(button.className).toContain('h-auto');
    expect(button.className).toContain('min-h-9');
  });

  it('wraps the 2FA action buttons instead of overflowing the card', () => {
    renderSection('ENABLED');

    const row = screen.getByRole('button', {
      name: 'Wyłącz 2FA',
    }).parentElement;
    expect(row?.className).toContain('flex-wrap');
  });

  it('shows the enrollment view after a successful setup', async () => {
    vi.mocked(setupTotp).mockResolvedValue({ ok: true, data: SETUP_DATA });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );

    expect(await screen.findByText('Pokaż klucz ręczny')).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Potwierdź i włącz 2FA' })
    ).toBeDisabled();
  });

  it('shows the setup error when enrollment fails to start', async () => {
    vi.mocked(setupTotp).mockResolvedValue({
      ok: false,
      error: 'Błąd serwera',
      code: 'failed',
    });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );

    expect(await screen.findByText('Błąd serwera')).toBeInTheDocument();
  });

  it('reveals and hides the manual key in the enrollment view', async () => {
    vi.mocked(setupTotp).mockResolvedValue({ ok: true, data: SETUP_DATA });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );
    await userEvent.click(await screen.findByText('Pokaż klucz ręczny'));

    expect(screen.getByDisplayValue(SETUP_DATA.secret)).toBeInTheDocument();
    expect(screen.getByText('Ukryj klucz ręczny')).toBeInTheDocument();

    await userEvent.click(screen.getByText('Ukryj klucz ręczny'));
    expect(
      screen.queryByDisplayValue(SETUP_DATA.secret)
    ).not.toBeInTheDocument();
  });

  it('cancels the enrollment back to the idle view', async () => {
    vi.mocked(setupTotp).mockResolvedValue({ ok: true, data: SETUP_DATA });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );
    await userEvent.click(
      await screen.findByRole('button', { name: 'Anuluj' })
    );

    expect(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    ).toBeInTheDocument();
  });

  it('confirms enrollment and shows the recovery codes once', async () => {
    vi.mocked(setupTotp).mockResolvedValue({ ok: true, data: SETUP_DATA });
    vi.mocked(confirmTotp).mockResolvedValue({
      ok: true,
      data: { recoveryCodes: RECOVERY_CODES },
    });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );
    await screen.findByText('Pokaż klucz ręczny');
    await typeCode('123456');

    const confirmButton = screen.getByRole('button', {
      name: 'Potwierdź i włącz 2FA',
    });
    await waitFor(() => expect(confirmButton).toBeEnabled());
    await userEvent.click(confirmButton);

    await waitFor(() =>
      expect(confirmTotp).toHaveBeenCalledWith(
        '123456',
        SETUP_DATA.recoveryCodes
      )
    );
    expect(await screen.findByText(RECOVERY_CODES[0])).toBeInTheDocument();
    expect(screen.getByText(RECOVERY_CODES[1])).toBeInTheDocument();

    await userEvent.click(
      screen.getByRole('button', { name: 'Zapisałem kody' })
    );
    expect(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    ).toBeInTheDocument();
  });

  it('shows the confirm error when the code is wrong', async () => {
    vi.mocked(setupTotp).mockResolvedValue({ ok: true, data: SETUP_DATA });
    vi.mocked(confirmTotp).mockResolvedValue({
      ok: false,
      error: 'Nieprawidłowy kod',
      code: 'invalid',
    });
    renderSection('DISABLED');

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    );
    await screen.findByText('Pokaż klucz ręczny');
    await typeCode('000000');
    await userEvent.click(
      screen.getByRole('button', { name: 'Potwierdź i włącz 2FA' })
    );

    expect(await screen.findByText('Nieprawidłowy kod')).toBeInTheDocument();
  });

  it('disables 2FA with the current code', async () => {
    vi.mocked(disableTotp).mockResolvedValue({ ok: true, data: { ok: true } });
    renderSection('ENABLED');

    await userEvent.click(screen.getByRole('button', { name: 'Wyłącz 2FA' }));

    expect(
      screen.getByText('Wprowadź aktualny kod, aby wyłączyć 2FA.')
    ).toBeInTheDocument();
    const submit = screen.getByRole('button', { name: 'Wyłącz 2FA' });
    expect(submit).toBeDisabled();

    await typeCode('123456');
    await waitFor(() => expect(submit).toBeEnabled());
    await userEvent.click(submit);

    await waitFor(() => expect(disableTotp).toHaveBeenCalledWith('123456'));
    await waitFor(() =>
      expect(
        screen.getByRole('button', { name: 'Nowe kody odzyskiwania' })
      ).toBeInTheDocument()
    );
  });

  it('shows the disable error when the code is wrong', async () => {
    vi.mocked(disableTotp).mockResolvedValue({
      ok: false,
      error: 'Nieprawidłowy kod',
      code: 'invalid',
    });
    renderSection('ENABLED');

    await userEvent.click(screen.getByRole('button', { name: 'Wyłącz 2FA' }));
    await typeCode('000000');
    await userEvent.click(screen.getByRole('button', { name: 'Wyłącz 2FA' }));

    expect(await screen.findByText('Nieprawidłowy kod')).toBeInTheDocument();
  });

  it('regenerates the recovery codes with the current code', async () => {
    vi.mocked(regenerateRecoveryCodes).mockResolvedValue({
      ok: true,
      data: { recoveryCodes: RECOVERY_CODES },
    });
    renderSection('ENABLED');

    await userEvent.click(
      screen.getByRole('button', { name: 'Nowe kody odzyskiwania' })
    );

    expect(
      screen.getByText(
        'Wprowadź aktualny kod, aby wygenerować nowe kody odzyskiwania.'
      )
    ).toBeInTheDocument();
    await typeCode('123456');
    const submit = screen.getByRole('button', { name: 'Generuj nowe kody' });
    await waitFor(() => expect(submit).toBeEnabled());
    await userEvent.click(submit);

    await waitFor(() =>
      expect(regenerateRecoveryCodes).toHaveBeenCalledWith('123456')
    );
    expect(await screen.findByText(RECOVERY_CODES[0])).toBeInTheDocument();
  });

  it('shows the regenerate error when the code is wrong', async () => {
    vi.mocked(regenerateRecoveryCodes).mockResolvedValue({
      ok: false,
      error: 'Nieprawidłowy kod',
      code: 'invalid',
    });
    renderSection('ENABLED');

    await userEvent.click(
      screen.getByRole('button', { name: 'Nowe kody odzyskiwania' })
    );
    await typeCode('000000');
    await userEvent.click(
      screen.getByRole('button', { name: 'Generuj nowe kody' })
    );

    expect(await screen.findByText('Nieprawidłowy kod')).toBeInTheDocument();
  });

  it('cancels the disable view back to the idle view', async () => {
    renderSection('ENABLED');

    await userEvent.click(screen.getByRole('button', { name: 'Wyłącz 2FA' }));
    await userEvent.click(screen.getByRole('button', { name: 'Anuluj' }));

    expect(
      screen.getByRole('button', { name: 'Nowe kody odzyskiwania' })
    ).toBeInTheDocument();
  });
});
