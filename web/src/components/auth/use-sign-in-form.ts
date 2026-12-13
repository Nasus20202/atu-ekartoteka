import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { startAuthExit } from '@/components/layout/auth-exit';
import { useTurnstile } from '@/hooks/use-turnstile';
import { clearApiData } from '@/platform/api/api-keys';
import { signIn } from '@/platform/session';

/** Form state and submit handling for the sign-in page. */
export function useSignInForm() {
  const [error, setError] = useState('');
  const turnstile = useTurnstile();

  const form = useForm({
    defaultValues: { email: '', password: '' },
    onSubmit: async ({ value }) => {
      try {
        // Nothing read for an earlier user of this tab may decide where to go
        await clearApiData();
        const result = await signIn({
          email: value.email,
          password: value.password,
          turnstileToken: turnstile.token,
        });

        if (result.ok) {
          startAuthExit();
        } else {
          setError(result.error);
        }
      } finally {
        // Reset Turnstile token after any login attempt (success or failure)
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
    error,
    turnstile,
    isFormDisabled: loading || turnstile.isPending,
    handleSubmit,
  };
}
