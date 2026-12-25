import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { startAuthExit } from '@/components/layout/auth-exit';
import { useTurnstile } from '@/hooks/use-turnstile';
import { clearApiData } from '@/platform/api/api-keys';
import { signIn } from '@/platform/session';

const INVALID_TOTP_MESSAGE = 'Nieprawidłowy kod uwierzytelniający';

/** Form state and submit handling for the sign-in page. */
export function useSignInForm() {
  const [error, setError] = useState('');
  const [totpRequired, setTotpRequired] = useState(false);
  const turnstile = useTurnstile();

  const form = useForm({
    defaultValues: { email: '', password: '', totpCode: '' },
    onSubmit: async ({ value }) => {
      try {
        // Nothing read for an earlier user of this tab may decide where to go
        await clearApiData();
        const result = await signIn({
          email: value.email,
          password: value.password,
          turnstileToken: turnstile.token,
          totpCode: totpRequired ? value.totpCode : undefined,
        });

        if (result.ok) {
          startAuthExit();
        } else if (result.totpRequired) {
          setTotpRequired(true);
          setError('');
        } else {
          // On the TOTP step the password was already verified; a refusal
          // here means the second factor was wrong, not the credentials.
          setError(totpRequired ? INVALID_TOTP_MESSAGE : result.error);
          // Clear a wrong TOTP code so the user can retry immediately.
          if (totpRequired) form.setFieldValue('totpCode', '');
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

  function resetTotp() {
    setTotpRequired(false);
    form.setFieldValue('totpCode', '');
    setError('');
  }

  return {
    form,
    loading,
    error,
    turnstile,
    totpRequired,
    resetTotp,
    // On the TOTP step the password is already verified and no Turnstile
    // widget is shown, so only the in-flight request blocks the form.
    isFormDisabled: totpRequired ? loading : loading || turnstile.isPending,
    handleSubmit,
  };
}
