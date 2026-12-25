import { ArrowLeft, Loader2 } from 'lucide-react';

import { TotpCodeField } from '@/components/auth/totp-code-field';
import { AuthLayout } from '@/components/layout/auth-layout';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';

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

/**
 * The second-factor step: only the TOTP code, centered, auto-submitting when
 * the sixth digit is entered. A way back to credentials stays available.
 */
export function TotpStep({
  form,
  loading,
  error,
  isFormDisabled,
  handleSubmit,
  onBack,
}: TotpStepProps) {
  return (
    <AuthLayout
      title="Weryfikacja dwuskładnikowa"
      description="Konto jest chronione kodem z aplikacji uwierzytelniającej"
    >
      <form onSubmit={handleSubmit} className="space-y-6">
        <form.Field name="totpCode">
          {(field) => (
            <TotpCodeField
              value={field.state.value}
              onChange={field.handleChange}
              onComplete={() => {
                if (!isFormDisabled) void form.handleSubmit();
              }}
              disabled={isFormDisabled}
              centered
              autoFocus
              hint="Wprowadź 6-cyfrowy kod z aplikacji uwierzytelniającej lub kod odzyskiwania."
            />
          )}
        </form.Field>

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
