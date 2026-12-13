import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { useTurnstile } from '@/hooks/use-turnstile';
import { newPasswordSchema } from '@/lib/auth/validation/password-schemas';
import {
  GENERIC_ERROR_MESSAGE,
  getErrorMessage,
} from '@/lib/shared/utils/error-message';
import { resetPassword } from '@/mutations/auth/reset-password';
import { unwrapResult } from '@/mutations/mutation-result';
import { useRouter } from '@/platform/router';

const MISSING_TOKEN_MESSAGE = 'Brak tokenu resetowania';
const REDIRECT_DELAY_MS = 2000;

/** Form state and submit handling for the password reset page. */
export function useResetPasswordForm(token: string | null) {
  const router = useRouter();
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState('');
  const turnstile = useTurnstile();

  const form = useForm({
    defaultValues: { password: '', confirmPassword: '' },
    validators: { onSubmit: newPasswordSchema },
    onSubmit: async ({ value }) => {
      if (!token) {
        setError(MISSING_TOKEN_MESSAGE);
        return;
      }

      try {
        unwrapResult(
          await resetPassword({
            token,
            password: value.password,
            turnstileToken: turnstile.token,
          })
        );

        setSuccess(true);
        setTimeout(() => {
          router.push('/login?reset=success');
        }, REDIRECT_DELAY_MS);
      } catch (err) {
        setError(getErrorMessage(err, GENERIC_ERROR_MESSAGE));
      } finally {
        // Reset Turnstile token after any reset attempt (success or failure)
        turnstile.reset();
      }
    },
  });

  const loading = useStore(form.store, (state) => state.isSubmitting);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError('');
    void form.handleSubmit();
  }

  return {
    form,
    loading,
    success,
    error,
    turnstile,
    isFormDisabled: loading || turnstile.isPending,
    handleSubmit,
  };
}
