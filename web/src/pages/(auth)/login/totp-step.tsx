import { ArrowLeft, Loader2 } from 'lucide-react';
import { useState } from 'react';

import { RecoveryCodeField } from '@/components/auth/recovery-code-field';
import { TotpCodeField } from '@/components/auth/totp-code-field';
import { AuthLayout } from '@/components/layout/auth-layout';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import { ViewTransition } from '@/components/ui/view-transition';

interface TotpStepProps {
  form: ReturnType<
    typeof import('@/components/auth/use-sign-in-form').useSignInForm
  >['form'];
  loading: boolean;
  error: string;
  isFormDisabled: boolean;
  handleSubmit: (event: React.FormEvent<HTMLFormElement>) => void;
  onBack: () => void;
}

type CodeMode = 'totp' | 'recovery';

/**
 * The second-factor step: the code entry, centered, auto-submitting when the
 * code is complete. The authenticator code goes into the six slots; a toggle
 * switches to a recovery code input for users without their device. A way
 * back to credentials stays available.
 */
export function TotpStep({
  form,
  loading,
  error,
  isFormDisabled,
  handleSubmit,
  onBack,
}: TotpStepProps) {
  const [mode, setMode] = useState<CodeMode>('totp');

  function switchMode(next: CodeMode) {
    setMode(next);
    form.setFieldValue('totpCode', '');
  }

  function submitIfEnabled() {
    if (!isFormDisabled) void form.handleSubmit();
  }

  return (
    <AuthLayout
      title="Weryfikacja dwuskładnikowa"
      description="Konto jest chronione kodem z aplikacji uwierzytelniającej"
    >
      <form onSubmit={handleSubmit} className="space-y-6">
        <ViewTransition view={mode}>
          <form.Field name="totpCode">
            {(field) =>
              mode === 'totp' ? (
                <TotpCodeField
                  value={field.state.value}
                  onChange={field.handleChange}
                  onComplete={submitIfEnabled}
                  disabled={isFormDisabled}
                  centered
                  autoFocus
                  hint="Wprowadź 6-cyfrowy kod z aplikacji uwierzytelniającej."
                />
              ) : (
                <RecoveryCodeField
                  value={field.state.value}
                  onChange={field.handleChange}
                  onComplete={submitIfEnabled}
                  disabled={isFormDisabled}
                  autoFocus
                />
              )
            }
          </form.Field>
        </ViewTransition>

        <div className="text-center">
          <Button
            type="button"
            variant="link"
            size="sm"
            onClick={() => switchMode(mode === 'totp' ? 'recovery' : 'totp')}
            disabled={isFormDisabled}
          >
            {mode === 'totp'
              ? 'Użyj kodu odzyskiwania'
              : 'Użyj kodu z aplikacji uwierzytelniającej'}
          </Button>
        </div>

        {loading && (
          <div className="flex items-center justify-center gap-2 text-sm text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            Weryfikacja...
          </div>
        )}

        <AnimatedAlert show={Boolean(error)} variant="destructive">
          {error}
        </AnimatedAlert>

        <Button
          type="button"
          variant="ghost"
          className="w-full"
          onClick={onBack}
          disabled={loading}
        >
          <ArrowLeft className="mr-2 h-4 w-4" />
          Wróć do logowania
        </Button>
      </form>
    </AuthLayout>
  );
}
