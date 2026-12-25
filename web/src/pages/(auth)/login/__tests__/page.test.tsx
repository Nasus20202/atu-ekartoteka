import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { startAuthExit } from '@/components/layout/auth-exit';
import LoginPage from '@/pages/(auth)/login/page';
import { useRouter, useSearchParams } from '@/platform/router';
import { signIn, signInWithGoogle, useSession } from '@/platform/session';

vi.mock('@/components/layout/auth-exit', () => ({ startAuthExit: vi.fn() }));

const mockPush = vi.fn();
const mockRefresh = vi.fn();

const mockGet = vi.fn((_key: string): string | null => null);

vi.mock('@/platform/session', () => ({
  signIn: vi.fn(),
  signInWithGoogle: vi.fn(),
  useSession: vi.fn(),
}));

vi.mock('@/platform/router', () => ({
  useRouter: vi.fn(),
  useSearchParams: vi.fn(),
}));

vi.mock('@/components/layout/auth-layout', () => ({
  AuthLayout: ({
    children,
  }: {
    children: React.ReactNode;
    title?: string;
    description?: string;
  }) => <div>{children}</div>,
}));

vi.mock('@marsidev/react-turnstile', () => ({
  Turnstile: ({
    onSuccess,
    onExpire,
    onError,
  }: {
    onSuccess: (token: string) => void;
    onExpire: () => void;
    onError: () => void;
  }) => (
    <div>
      <button type="button" onClick={() => onSuccess('turnstile-token')}>
        turnstile-success
      </button>
      <button type="button" onClick={onExpire}>
        turnstile-expire
      </button>
      <button type="button" onClick={onError}>
        turnstile-error
      </button>
    </div>
  ),
}));

global.fetch = vi.fn();

function mockFetch({
  googleEnabled = false,
  turnstileEnabled = false,
}: {
  googleEnabled?: boolean;
  turnstileEnabled?: boolean;
} = {}) {
  vi.mocked(fetch).mockImplementation((url) => {
    if (String(url).includes('/api/account/me')) {
      return Promise.resolve(Response.json(account));
    }
    if (String(url).includes('/api/config/google')) {
      return Promise.resolve({
        ok: true,
        json: async () => ({ enabled: googleEnabled }),
      } as Response);
    }
    return Promise.resolve({
      ok: true,
      json: async () => ({
        enabled: turnstileEnabled,
        siteKey: turnstileEnabled ? 'site-key' : null,
      }),
    } as Response);
  });
}

let account: { role: string; status: string } = {
  role: 'TENANT',
  status: 'APPROVED',
};

function setSessionStatus(
  status: 'authenticated' | 'unauthenticated',
  mustChangePassword = false
) {
  vi.mocked(useSession).mockReturnValue({
    status,
    data:
      status === 'authenticated'
        ? {
            user: { id: 'user-1', mustChangePassword },
            expires: '2099-01-01T00:00:00.000Z',
          }
        : null,
    update: vi.fn(),
  } as unknown as ReturnType<typeof useSession>);
}

/** A sign-in that succeeds: the session provider then reports the session. */
function signInSucceeds() {
  vi.mocked(signIn).mockImplementation(async () => {
    setSessionStatus('authenticated');
    return { ok: true };
  });
}

async function submitLogin() {
  await userEvent.type(screen.getByLabelText('Email'), 'user@example.com');
  await userEvent.type(screen.getByLabelText('Hasło'), 'password123');
  await userEvent.click(screen.getByRole('button', { name: 'Zaloguj się' }));
}

/** Lets a second navigation, if the page made one, happen before the count is read. */
const settle = () => new Promise((resolve) => setTimeout(resolve, 30));

function setupMocks() {
  account = { role: 'TENANT', status: 'APPROVED' };
  vi.mocked(useSession).mockReturnValue({
    status: 'unauthenticated',
    data: null,
    update: vi.fn(),
  } as ReturnType<typeof useSession>);
  vi.mocked(useRouter).mockReturnValue({
    push: mockPush,
    refresh: mockRefresh,
  } as never);
  vi.mocked(useSearchParams).mockReturnValue({ get: mockGet } as never);
}

describe('LoginPage - form fields and actions', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGet.mockReturnValue(null);
    setupMocks();
    mockFetch({ googleEnabled: true });
  });

  it('shows instructional placeholders', async () => {
    render(<LoginPage />);
    await waitFor(() =>
      expect(screen.queryByTestId('turnstile-skeleton')).not.toBeInTheDocument()
    );

    expect(screen.getByLabelText('Email')).toHaveAttribute(
      'placeholder',
      'Wprowadź adres e-mail'
    );
    expect(screen.getByLabelText('Hasło')).toHaveAttribute(
      'placeholder',
      'Wprowadź hasło'
    );
  });

  it('reveals and hides the password', async () => {
    const user = userEvent.setup();
    render(<LoginPage />);

    const password = screen.getByLabelText('Hasło');
    expect(password).toHaveAttribute('type', 'password');

    await user.click(screen.getByRole('button', { name: 'Pokaż hasło' }));
    expect(password).toHaveAttribute('type', 'text');

    await user.click(screen.getByRole('button', { name: 'Ukryj hasło' }));
    expect(password).toHaveAttribute('type', 'password');
  });

  it('orders submit, Google divider and registration link', async () => {
    render(<LoginPage />);

    const submit = screen.getByRole('button', { name: 'Zaloguj się' });
    const google = await screen.findByRole('button', {
      name: /Zaloguj się przez Google/,
    });
    const divider = screen.getByText('Lub');
    const register = screen.getByRole('link', { name: 'Zarejestruj się' });

    expect(isAfter(divider, submit)).toBe(true);
    expect(isAfter(google, divider)).toBe(true);
    expect(isAfter(register, google)).toBe(true);
  });

  it('reserves the OAuth slot until the config resolves', async () => {
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/config/google')) {
        return new Promise(() => {});
      }
      return Promise.resolve({
        ok: true,
        json: async () => ({ enabled: false, siteKey: null }),
      } as Response);
    });

    render(<LoginPage />);
    // Let the Turnstile config settle; the Google request stays pending on purpose
    await waitFor(() =>
      expect(screen.queryByTestId('turnstile-skeleton')).not.toBeInTheDocument()
    );

    expect(screen.getByTestId('google-slot-skeleton')).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: /Zaloguj się przez Google/ })
    ).not.toBeInTheDocument();
  });

  it('shows a spinner and a loading label while submitting', async () => {
    vi.mocked(signIn).mockImplementation(() => new Promise(() => {}));

    render(<LoginPage />);

    await userEvent.type(screen.getByLabelText('Email'), 'user@example.com');
    await userEvent.type(screen.getByLabelText('Hasło'), 'password123');
    await userEvent.click(screen.getByRole('button', { name: 'Zaloguj się' }));

    const button = screen.getByRole('button', { name: /Logowanie/ });
    expect(button).toBeDisabled();
  });
});

function isAfter(node: Node, reference: Node) {
  return Boolean(
    reference.compareDocumentPosition(node) & Node.DOCUMENT_POSITION_FOLLOWING
  );
}

describe('LoginPage - Google sign-in button visibility', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGet.mockReturnValue(null);
    setupMocks();
  });

  it('hides Google button and separator when Google is disabled', async () => {
    mockFetch({ googleEnabled: false });
    render(<LoginPage />);

    await waitFor(() => {
      expect(
        screen.queryByText('Zaloguj się przez Google')
      ).not.toBeInTheDocument();
      expect(screen.queryByText('Lub')).not.toBeInTheDocument();
    });
  });

  it('shows Google button and separator when Google is enabled', async () => {
    mockFetch({ googleEnabled: true });
    render(<LoginPage />);

    await waitFor(() => {
      expect(screen.getByText('Zaloguj się przez Google')).toBeInTheDocument();
      expect(screen.getByText('Lub')).toBeInTheDocument();
    });
  });

  it('hides Google button when Google config fetch fails', async () => {
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/config/google')) {
        return Promise.reject(new Error('Network error'));
      }
      return Promise.resolve({
        ok: true,
        json: async () => ({ enabled: false, siteKey: null }),
      } as Response);
    });

    render(<LoginPage />);

    await waitFor(() => {
      expect(
        screen.queryByText('Zaloguj się przez Google')
      ).not.toBeInTheDocument();
    });
  });
});

describe('LoginPage - form submission', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGet.mockReturnValue(null);
    setupMocks();
    mockFetch();
  });

  it('goes once to the dashboard after a successful login of a tenant', async () => {
    signInSucceeds();
    render(<LoginPage />);

    await submitLogin();

    await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/dashboard'));
    expect(startAuthExit).toHaveBeenCalled();
    await settle();
    // The old page pushed the target and then '/', which redirected again
    expect(mockPush).toHaveBeenCalledTimes(1);
    expect(mockPush).not.toHaveBeenCalledWith('/');
  });

  it('goes once to the admin area after a successful login of an admin', async () => {
    account = { role: 'ADMIN', status: 'APPROVED' };
    signInSucceeds();
    render(<LoginPage />);

    await submitLogin();

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith('/admin/apartments')
    );
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
  });

  it('goes straight to the change page when the password must be changed', async () => {
    mockGet.mockImplementation((key) =>
      key === 'callbackUrl' ? '/dashboard/charges' : null
    );
    vi.mocked(signIn).mockImplementation(async () => {
      setSessionStatus('authenticated', true);
      return { ok: true };
    });
    render(<LoginPage />);

    await submitLogin();

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith('/change-password')
    );
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
    expect(
      vi
        .mocked(fetch)
        .mock.calls.some(([url]) => String(url).includes('/api/account/me'))
    ).toBe(false);
  });

  it('opens the dashboard when the account cannot be read', async () => {
    signInSucceeds();
    render(<LoginPage />);
    await waitFor(() =>
      expect(screen.queryByTestId('turnstile-skeleton')).not.toBeInTheDocument()
    );
    vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 500 }));

    await submitLogin();

    await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/dashboard'));
  });

  it('opens once the page the visitor asked for, without reading the account', async () => {
    mockGet.mockImplementation((key) =>
      key === 'callbackUrl' ? '/dashboard/votings/abc?tab=1' : null
    );
    signInSucceeds();
    render(<LoginPage />);

    await submitLogin();

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith('/dashboard/votings/abc?tab=1')
    );
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
    expect(
      vi
        .mocked(fetch)
        .mock.calls.filter(([url]) => String(url).includes('/api/account/me'))
    ).toHaveLength(0);
  });

  it.each([
    'https://evil.example/',
    '//evil.example/phish',
    '/.//evil.example/phish',
    '/a/..//evil.example',
    '/%2e//evil.example',
    '/..//evil.example',
    '/\\evil.example',
  ])('ignores the requested address %s', async (callbackUrl) => {
    mockGet.mockImplementation((key) =>
      key === 'callbackUrl' ? callbackUrl : null
    );
    signInSucceeds();
    render(<LoginPage />);

    await submitLogin();

    await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/dashboard'));
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
    for (const [target] of mockPush.mock.calls) {
      expect(String(target).startsWith('//')).toBe(false);
      expect(String(target)).not.toContain('evil.example');
    }
  });

  it('does not navigate when the sign-in is refused', async () => {
    vi.mocked(signIn).mockResolvedValue({
      ok: false,
      error: 'Nieprawidłowy email lub hasło',
    });
    render(<LoginPage />);

    await submitLogin();

    await screen.findByText('Nieprawidłowy email lub hasło');
    expect(mockPush).not.toHaveBeenCalled();
    expect(startAuthExit).not.toHaveBeenCalled();
  });

  it('shows error message when credentials are invalid', async () => {
    vi.mocked(signIn).mockResolvedValue({
      ok: false,
      error: 'Nieprawidłowy email lub hasło',
    });

    render(<LoginPage />);

    await userEvent.type(screen.getByLabelText('Email'), 'user@example.com');
    await userEvent.type(screen.getByLabelText('Hasło'), 'wrongpassword');
    await userEvent.click(screen.getByRole('button', { name: 'Zaloguj się' }));

    await waitFor(() => {
      expect(
        screen.getByText('Nieprawidłowy email lub hasło')
      ).toBeInTheDocument();
    });
  });

  it('shows password-reset success message when reset=success param is present', async () => {
    mockGet.mockImplementation((key: string) =>
      key === 'reset' ? 'success' : null
    );

    render(<LoginPage />);

    await waitFor(() => {
      expect(
        screen.getByText('Hasło zostało zmienione. Możesz się teraz zalogować.')
      ).toBeInTheDocument();
    });
  });

  it('sends an already signed-in visitor once to the home of the role', async () => {
    account = { role: 'ADMIN', status: 'APPROVED' };
    setSessionStatus('authenticated');

    const { rerender } = render(<LoginPage />);

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith('/admin/apartments')
    );
    rerender(<LoginPage />);
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
  });

  it('sends an already signed-in visitor to the page that asked for the sign-in', async () => {
    mockGet.mockImplementation((key) =>
      key === 'callbackUrl' ? '/dashboard/payments' : null
    );
    setSessionStatus('authenticated');

    render(<LoginPage />);

    await waitFor(() =>
      expect(mockPush).toHaveBeenCalledWith('/dashboard/payments')
    );
    await settle();
    expect(mockPush).toHaveBeenCalledTimes(1);
  });

  it('marks the page as busy while a signed-in visitor is being sent away', async () => {
    setSessionStatus('authenticated');

    const { container } = render(<LoginPage />);

    expect(
      container.querySelector('[data-app-busy="redirect"]')
    ).not.toBeNull();
    await waitFor(() => expect(mockPush).toHaveBeenCalled());
  });

  it('marks the page as busy while the session is still being read', async () => {
    vi.mocked(useSession).mockReturnValue({
      status: 'loading',
      data: null,
      update: vi.fn(),
    } as ReturnType<typeof useSession>);

    const { container } = render(<LoginPage />);
    await waitFor(() =>
      expect(screen.queryByTestId('turnstile-skeleton')).not.toBeInTheDocument()
    );

    expect(container.querySelector('[data-app-busy="session"]')).not.toBeNull();
    expect(screen.getByLabelText('Email')).toBeInTheDocument();
    expect(mockPush).not.toHaveBeenCalled();
  });

  it('is not busy for an anonymous visitor', async () => {
    const { container } = render(<LoginPage />);
    await waitFor(() =>
      expect(screen.queryByTestId('turnstile-skeleton')).not.toBeInTheDocument()
    );

    expect(container.querySelector('[data-app-busy]')).toBeNull();
  });

  it('requires turnstile token when enabled and submits it after success', async () => {
    mockFetch({ turnstileEnabled: true });
    signInSucceeds();

    render(<LoginPage />);

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Zaloguj się' })
      ).toBeDisabled();
    });

    await userEvent.type(screen.getByLabelText('Email'), 'user@example.com');
    await userEvent.type(screen.getByLabelText('Hasło'), 'password123');
    await userEvent.click(
      screen.getByRole('button', { name: 'turnstile-success' })
    );

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Zaloguj się' })
      ).not.toBeDisabled();
    });

    await userEvent.click(screen.getByRole('button', { name: 'Zaloguj się' }));

    await waitFor(() => {
      expect(signIn).toHaveBeenCalledWith({
        email: 'user@example.com',
        password: 'password123',
        turnstileToken: 'turnstile-token',
      });
    });
  });

  it('starts Google sign-in flow when button is clicked', async () => {
    mockFetch({ googleEnabled: true });

    render(<LoginPage />);

    await waitFor(() => {
      expect(screen.getByText('Zaloguj się przez Google')).toBeInTheDocument();
    });

    await userEvent.click(screen.getByText('Zaloguj się przez Google'));

    expect(signInWithGoogle).toHaveBeenCalledWith('/dashboard');
  });

  it('says so when the Google sign-in came back refused', async () => {
    mockGet.mockImplementation((key) =>
      key === 'error' ? 'AccessDenied' : null
    );

    render(<LoginPage />);

    expect(
      await screen.findByText(
        'Logowanie przez Google nie powiodło się. Spróbuj ponownie.'
      )
    ).toBeInTheDocument();
  });
});

describe('LoginPage - second factor step', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGet.mockReturnValue(null);
    setupMocks();
    mockFetch();
    // input-otp calls document.elementFromPoint for pointer handling, which
    // jsdom does not implement.
    document.elementFromPoint = vi.fn(() => null);
  });

  const otpInput = () =>
    document.querySelector('input[autocomplete="one-time-code"]')!;

  /** Signs in with credentials the server answers with a TOTP challenge. */
  function totpChallenge() {
    vi.mocked(signIn).mockResolvedValue({
      ok: false,
      error: 'Wprowadź kod z aplikacji uwierzytelniającej',
      totpRequired: true,
    });
  }

  it('replaces the credentials form with the code step when the server asks for a second factor', async () => {
    totpChallenge();
    render(<LoginPage />);

    await submitLogin();

    await screen.findByRole('button', { name: 'Wróć do logowania' });
    expect(screen.queryByLabelText('Email')).not.toBeInTheDocument();
    expect(
      screen.getByText(/Wprowadź 6-cyfrowy kod z aplikacji uwierzytelniającej/)
    ).toBeInTheDocument();
    expect(mockPush).not.toHaveBeenCalled();
  });

  it('submits the code automatically on the sixth digit and passes it to the sign-in', async () => {
    vi.mocked(signIn)
      .mockResolvedValueOnce({
        ok: false,
        error: 'Wprowadź kod z aplikacji uwierzytelniającej',
        totpRequired: true,
      })
      .mockImplementationOnce(async () => {
        setSessionStatus('authenticated');
        return { ok: true };
      });
    render(<LoginPage />);

    await submitLogin();
    await screen.findByRole('button', { name: 'Wróć do logowania' });

    await userEvent.type(otpInput(), '123456');

    await waitFor(() => expect(signIn).toHaveBeenCalledTimes(2));
    expect(vi.mocked(signIn).mock.calls[1]?.[0]).toMatchObject({
      email: 'user@example.com',
      password: 'password123',
      totpCode: '123456',
    });
  });

  it('shows the second-factor error and clears the code when the code is wrong', async () => {
    vi.mocked(signIn)
      .mockResolvedValueOnce({
        ok: false,
        error: 'Wprowadź kod z aplikacji uwierzytelniającej',
        totpRequired: true,
      })
      .mockResolvedValueOnce({ ok: false, error: 'invalid-code' });
    render(<LoginPage />);

    await submitLogin();
    await screen.findByRole('button', { name: 'Wróć do logowania' });

    await userEvent.type(otpInput(), '000000');

    await screen.findByText('Nieprawidłowy kod uwierzytelniający');
    await waitFor(() => expect(otpInput()).toHaveValue(''));
    // The credentials error must not replace the second-factor message.
    expect(
      screen.queryByText('Nieprawidłowy email lub hasło')
    ).not.toBeInTheDocument();
  });

  it('returns to the credentials step without losing the entered email', async () => {
    totpChallenge();
    render(<LoginPage />);

    await submitLogin();
    await screen.findByRole('button', { name: 'Wróć do logowania' });

    await userEvent.click(
      screen.getByRole('button', { name: 'Wróć do logowania' })
    );

    expect(screen.getByLabelText('Email')).toHaveValue('user@example.com');
    expect(screen.getByLabelText('Hasło')).toBeInTheDocument();
  });

  it('shows a spinner and blocks the input while the code is verified', async () => {
    vi.mocked(signIn)
      .mockResolvedValueOnce({
        ok: false,
        error: 'Wprowadź kod z aplikacji uwierzytelniającej',
        totpRequired: true,
      })
      .mockImplementationOnce(() => new Promise(() => {}));
    render(<LoginPage />);

    await submitLogin();
    await screen.findByRole('button', { name: 'Wróć do logowania' });

    await userEvent.type(otpInput(), '123456');

    await screen.findByText('Weryfikacja...');
    expect(otpInput()).toBeDisabled();
    expect(
      screen.getByRole('button', { name: 'Wróć do logowania' })
    ).toBeDisabled();
  });

  it('signs in with a recovery code entered in the recovery input', async () => {
    vi.mocked(signIn)
      .mockResolvedValueOnce({
        ok: false,
        error: 'Wprowadź kod z aplikacji uwierzytelniającej',
        totpRequired: true,
      })
      .mockImplementationOnce(async () => {
        setSessionStatus('authenticated');
        return { ok: true };
      });
    render(<LoginPage />);

    await submitLogin();
    await screen.findByRole('button', { name: 'Wróć do logowania' });

    await userEvent.click(
      screen.getByRole('button', { name: 'Użyj kodu odzyskiwania' })
    );
    const recoveryInput = screen.getByLabelText('Kod odzyskiwania');
    await userEvent.type(recoveryInput, 'ABCD-EFGH-IJKL');

    await waitFor(() => expect(signIn).toHaveBeenCalledTimes(2));
    expect(vi.mocked(signIn).mock.calls[1]?.[0]).toMatchObject({
      totpCode: 'ABCD-EFGH-IJKL',
    });
  });
});
