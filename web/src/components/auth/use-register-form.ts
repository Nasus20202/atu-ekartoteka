import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { useTurnstile } from '@/hooks/use-turnstile';
import { registerSchema } from '@/lib/auth/validation/password-schemas';
import {
  GENERIC_ERROR_MESSAGE,
  getErrorMessage,
} from '@/lib/shared/utils/error-message';
import { register } from '@/mutations/auth/register';
import { unwrapResult } from '@/mutations/mutation-result';
import { useRouter } from '@/platform/router';
import { reloadSession } from '@/platform/session';

const AUTO_LOGIN_FAILED_MESSAGE =
  'Konto utworzone, ale nie udało się zalogować automatycznie. Zaloguj się ręcznie.';

/** Form state and submit handling for the registration page. */
export function useRegisterForm(isFirstAdmin: boolean) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const turnstile = useTurnstile();

  const form = useForm({
    defaultValues: {
      email: '',
      password: '',
      confirmPassword: '',
      name: '',
    },
    validators: { onSubmit: registerSchema },
    onSubmit: async ({ value }) => {
      try {
        unwrapResult(
          await register({
            email: value.email,
            password: value.password,
            name: value.name || undefined,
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
        // Reset Turnstile token after any registration attempt (success or failure)
        turnstile.reset();
      }
    },
  });

  const submitting = useStore(form.store, (state) => state.isSubmitting);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSuccess(false);
    void form.handleSubmit();
  }

  return {
    form,
    loading: submitting,
    error,
    success,
    turnstile,
    isFormDisabled: submitting || turnstile.isPending,
    handleSubmit,
  };
}
