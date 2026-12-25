import { Loader2 } from 'lucide-react';

import { GoogleSignInSlot } from '@/components/auth/google-sign-in';
import { TurnstileField } from '@/components/auth/turnstile-field';
import { AuthLayout } from '@/components/layout/auth-layout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { AUTH_PLACEHOLDERS } from '@/lib/auth/rules/form-placeholders';
import { Link } from '@/platform/router/link';

interface CredentialsStepProps {
  form: ReturnType<
    typeof import('@/components/auth/use-sign-in-form').useSignInForm
  >['form'];
  loading: boolean;
  error: string;
  turnstile: ReturnType<
    typeof import('@/components/auth/use-sign-in-form').useSignInForm
  >['turnstile'];
  isFormDisabled: boolean;
  handleSubmit: (event: React.FormEvent<HTMLFormElement>) => void;
  onGoogleSignIn: () => void;
  resetSuccess: boolean;
  googleFailed: boolean;
}

const GOOGLE_FAILED_MESSAGE =
  'Logowanie przez Google nie powiodło się. Spróbuj ponownie.';

/** The credentials step: email, password, Turnstile and the sign-in submit. */
export function CredentialsStep({
  form,
  loading,
  error,
  turnstile,
  isFormDisabled,
  handleSubmit,
  onGoogleSignIn,
  resetSuccess,
  googleFailed,
}: CredentialsStepProps) {
  return (
    <AuthLayout
      title="ATU Ekartoteka"
      description="Wprowadź dane logowania, aby uzyskać dostęp do konta"
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <form.Field name="email">
            {(field) => (
              <Input
                id="email"
                type="email"
                placeholder={AUTH_PLACEHOLDERS.email}
                autoComplete="email"
                required
                value={field.state.value}
                onChange={(e) => field.handleChange(e.target.value)}
                onBlur={field.handleBlur}
              />
            )}
          </form.Field>
        </div>
        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <Label htmlFor="password">Hasło</Label>
            <Link
              href="/forgot-password"
              className="text-xs font-medium text-primary hover:underline"
            >
              Przywracanie hasła
            </Link>
          </div>
          <form.Field name="password">
            {(field) => (
              <PasswordInput
                id="password"
                placeholder={AUTH_PLACEHOLDERS.password}
                autoComplete="current-password"
                required
                value={field.state.value}
                onChange={field.handleChange}
                onBlur={field.handleBlur}
              />
            )}
          </form.Field>
        </div>

        {resetSuccess && (
          <Alert className="border-green-200 bg-green-50 dark:border-green-900 dark:bg-green-950/30">
            <AlertDescription className="text-green-800 dark:text-green-400">
              Hasło zostało zmienione. Możesz się teraz zalogować.
            </AlertDescription>
          </Alert>
        )}

        <AnimatedAlert show={Boolean(error)} variant="destructive">
          {error}
        </AnimatedAlert>

        {googleFailed && !error && (
          <Alert variant="destructive">
            <AlertDescription>{GOOGLE_FAILED_MESSAGE}</AlertDescription>
          </Alert>
        )}

        <TurnstileField turnstile={turnstile} />

        <Button type="submit" className="w-full" disabled={isFormDisabled}>
          {loading ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              Logowanie...
            </>
          ) : (
            'Zaloguj się'
          )}
        </Button>

        <GoogleSignInSlot onClick={onGoogleSignIn} />

        <div className="text-center text-sm">
          <span className="text-muted-foreground">Nie masz konta? </span>
          <Link
            href="/register"
            className="font-medium text-primary hover:underline"
          >
            Zarejestruj się
          </Link>
        </div>
      </form>
    </AuthLayout>
  );
}
