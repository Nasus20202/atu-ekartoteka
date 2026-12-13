import { useState } from 'react';

import { useTurnstile } from '@/hooks/use-turnstile';
import {
  MIN_PASSWORD_LENGTH,
  PASSWORD_TOO_SHORT_MESSAGE,
} from '@/lib/auth/rules/password-rules';
import {
  GENERIC_ERROR_MESSAGE,
  getErrorMessage,
} from '@/lib/shared/utils/error-message';
import { register } from '@/mutations/auth/register';
import { unwrapResult } from '@/mutations/mutation-result';
import { useRouter } from '@/platform/router';
import { reloadSession } from '@/platform/session';

const PASSWORDS_MISMATCH_MESSAGE = 'Hasła nie są identyczne';
const AUTO_LOGIN_FAILED_MESSAGE =
  'Konto utworzone, ale nie udało się zalogować automatycznie. Zaloguj się ręcznie.';

/** Form state and submit handling for the registration page. */
export function useRegisterForm(isFirstAdmin: boolean) {
  const router = useRouter();
  const [formData, setFormData] = useState({
    email: '',
    password: '',
    confirmPassword: '',
    name: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const turnstile = useTurnstile();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSuccess(false);

    if (formData.password !== formData.confirmPassword) {
      setError(PASSWORDS_MISMATCH_MESSAGE);
      return;
    }

    if (formData.password.length < MIN_PASSWORD_LENGTH) {
      setError(PASSWORD_TOO_SHORT_MESSAGE);
      return;
    }

    setLoading(true);

    try {
      unwrapResult(
        await register({
          email: formData.email,
          password: formData.password,
          name: formData.name || undefined,
          isFirstAdmin,
          turnstileToken: turnstile.token,
        })
      );

      setSuccess(true);
      // The registration answer has set the session; read it once
      if (!(await reloadSession())) {
        throw new Error(AUTO_LOGIN_FAILED_MESSAGE);
      }

      router.push('/dashboard');
    } catch (err) {
      setSuccess(false);
      setError(getErrorMessage(err, GENERIC_ERROR_MESSAGE));
    } finally {
      setLoading(false);
      // Reset Turnstile token after any registration attempt (success or failure)
      turnstile.reset();
    }
  };

  return {
    formData,
    setFormData,
    loading,
    error,
    success,
    turnstile,
    isFormDisabled: loading || turnstile.isPending,
    handleSubmit,
  };
}
