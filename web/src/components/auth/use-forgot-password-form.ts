import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { useTurnstile } from '@/hooks/use-turnstile';
import {
  GENERIC_ERROR_MESSAGE,
  getErrorMessage,
} from '@/lib/shared/utils/error-message';
import { forgotPassword } from '@/mutations/auth/forgot-password';
import { unwrapResult } from '@/mutations/mutation-result';

/** Form state and submit handling for the forgotten-password page. */
export function useForgotPasswordForm() {
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState('');
  const turnstile = useTurnstile();

  const form = useForm({
    defaultValues: { email: '' },
    onSubmit: async ({ value }) => {
      try {
        unwrapResult(
          await forgotPassword({
            email: value.email,
            turnstileToken: turnstile.token,
          })
        );

        setSuccess(true);
      } catch (err) {
        setError(getErrorMessage(err, GENERIC_ERROR_MESSAGE));
      } finally {
        // Reset Turnstile token after any request attempt (success or failure)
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
