import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import RegisterPage from '@/pages/(auth)/register/page';
import { useRouter } from '@/platform/router';
import { reloadSession } from '@/platform/session';

const { registerActionMock } = vi.hoisted(() => ({
  registerActionMock: vi.fn(),
}));

vi.mock('@/mutations/auth/register', () => ({
  register: registerActionMock,
}));

vi.mock('@/platform/session', () => ({
  reloadSession: vi.fn(),
}));

const SIGNED_IN = {
  user: { id: 'u1', mustChangePassword: false },
  expires: '2099-01-01T00:00:00.000Z',
};

const pushMock = vi.fn();
const refreshMock = vi.fn();

vi.mock('@/platform/router', () => ({
  useRouter: vi.fn(),
}));

vi.mock('@/components/layout/auth-layout', () => ({
  AuthLayout: ({
    children,
    title,
    description,
  }: {
    children: React.ReactNode;
    title?: string;
    description?: string;
  }) => (
    <div>
      {title && <h1>{title}</h1>}
      {description && <p>{description}</p>}
      {children}
    </div>
  ),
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

describe('RegisterPage', () => {
  let consoleErrorSpy: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    registerActionMock.mockResolvedValue({
      ok: true,
      data: { requiresVerification: true },
    });
    vi.clearAllMocks();
    consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    vi.mocked(useRouter).mockReturnValue({
      push: pushMock,
      refresh: refreshMock,
    } as unknown as ReturnType<typeof useRouter>);

    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ needsSetup: false }),
        } as Response);
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ enabled: false, siteKey: null }),
        } as Response);
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });
  });

  afterEach(() => {
    consoleErrorSpy.mockRestore();
  });

  it('shows instructional placeholders and toggles each password independently', async () => {
    const user = userEvent.setup();
    render(<RegisterPage />);

    expect(
      await screen.findByLabelText('Imię i nazwisko (opcjonalne)')
    ).toHaveAttribute('placeholder', 'Wprowadź imię i nazwisko');
    expect(screen.getByLabelText('Email')).toHaveAttribute(
      'placeholder',
      'Wprowadź adres e-mail'
    );

    const password = screen.getByLabelText('Hasło');
    const confirmPassword = screen.getByLabelText('Potwierdź hasło');
    expect(password).toHaveAttribute('placeholder', 'Wprowadź hasło');
    expect(confirmPassword).toHaveAttribute('placeholder', 'Powtórz hasło');

    const toggles = screen.getAllByRole('button', { name: 'Pokaż hasło' });
    expect(toggles).toHaveLength(2);

    await user.click(toggles[0]);
    expect(password).toHaveAttribute('type', 'text');
    expect(confirmPassword).toHaveAttribute('type', 'password');
  });

  it('reads the session set by the registration and opens the dashboard', async () => {
    vi.mocked(reloadSession).mockResolvedValue(SIGNED_IN);

    render(<RegisterPage />);

    fireEvent.change(await screen.findByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'password123' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'password123' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Zarejestruj się' }));

    await waitFor(() => {
      expect(pushMock).toHaveBeenCalledExactlyOnceWith('/dashboard');
    });
    expect(reloadSession).toHaveBeenCalledOnce();
    expect(refreshMock).not.toHaveBeenCalled();
  });

  it('shows a manual-login error when no session comes back', async () => {
    vi.mocked(reloadSession).mockResolvedValue(null);

    render(<RegisterPage />);

    fireEvent.change(await screen.findByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'password123' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'password123' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Zarejestruj się' }));

    await waitFor(() => {
      expect(
        screen.getByText(
          'Konto utworzone, ale nie udało się zalogować automatycznie. Zaloguj się ręcznie.'
        )
      ).toBeInTheDocument();
    });
    expect(pushMock).not.toHaveBeenCalled();
  });

  it('shows validation error when passwords do not match', async () => {
    render(<RegisterPage />);

    fireEvent.change(await screen.findByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'password123' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'different123' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Zarejestruj się' }));

    expect(
      await screen.findByText('Hasła nie są identyczne')
    ).toBeInTheDocument();
  });

  it('shows validation error when password is too short', async () => {
    render(<RegisterPage />);

    fireEvent.change(await screen.findByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'short' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'short' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Zarejestruj się' }));

    // The static hint and the field error both show the rule
    await waitFor(() =>
      expect(
        screen.getAllByText('Hasło musi mieć co najmniej 8 znaków').length
      ).toBeGreaterThan(1)
    );
  });

  it('renders initial admin mode when setup is required', async () => {
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ needsSetup: true }),
        } as Response);
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ enabled: false, siteKey: null }),
        } as Response);
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });

    render(<RegisterPage />);

    await waitFor(() => {
      expect(
        screen.getByRole('heading', { name: 'Konfiguracja początkowa' })
      ).toBeInTheDocument();
      expect(
        screen.getByRole('button', { name: 'Utwórz konto administratora' })
      ).toBeInTheDocument();
    });
  });

  it('requires turnstile token when enabled before allowing submit', async () => {
    const user = userEvent.setup();
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ needsSetup: false }),
        } as Response);
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ enabled: true, siteKey: 'site-key' }),
        } as Response);
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });
    vi.mocked(reloadSession).mockResolvedValue(SIGNED_IN);

    render(<RegisterPage />);

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Zarejestruj się' })
      ).toBeDisabled();
    });

    fireEvent.change(screen.getByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'password123' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'password123' },
    });

    await user.click(screen.getByRole('button', { name: 'turnstile-success' }));

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Zarejestruj się' })
      ).not.toBeDisabled();
    });
  });

  it('falls back when setup check fails', async () => {
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.reject(new Error('setup failed'));
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ enabled: false, siteKey: null }),
        } as Response);
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });

    render(<RegisterPage />);

    await waitFor(() => {
      expect(
        screen.getByRole('heading', { name: 'Rejestracja' })
      ).toBeInTheDocument();
      expect(
        screen.getByRole('button', { name: 'Zarejestruj się' })
      ).toBeInTheDocument();
    });
  });

  it('falls back when turnstile config fails', async () => {
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ needsSetup: false }),
        } as Response);
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.reject(new Error('turnstile failed'));
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });

    render(<RegisterPage />);

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Zarejestruj się' })
      ).not.toBeDisabled();
    });
  });

  it('shows registration api error', async () => {
    registerActionMock.mockResolvedValueOnce({
      ok: false,
      code: 'invalid',
      error: 'Email już istnieje',
    });
    vi.mocked(fetch).mockImplementation((url) => {
      if (String(url).includes('/api/setup/check')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ needsSetup: false }),
        } as Response);
      }

      if (String(url).includes('/api/config/turnstile')) {
        return Promise.resolve({
          ok: true,
          json: async () => ({ enabled: false, siteKey: null }),
        } as Response);
      }

      return Promise.reject(new Error('Unknown endpoint'));
    });

    render(<RegisterPage />);

    fireEvent.change(await screen.findByLabelText('Email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Hasło'), {
      target: { value: 'password123' },
    });
    fireEvent.change(screen.getByLabelText('Potwierdź hasło'), {
      target: { value: 'password123' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Zarejestruj się' }));

    await waitFor(() => {
      expect(screen.getByText('Email już istnieje')).toBeInTheDocument();
    });
  });
});
