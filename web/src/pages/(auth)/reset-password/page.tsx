import { AlertCircle, CheckCircle } from 'lucide-react';
import { Suspense } from 'react';

import { AuthLoading } from '@/components/auth/auth-loading';
import { TurnstileField } from '@/components/auth/turnstile-field';
import { useResetPasswordForm } from '@/components/auth/use-reset-password-form';
import { AuthLayout } from '@/components/layout/auth-layout';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import { FieldError } from '@/components/ui/field-error';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { AUTH_PLACEHOLDERS } from '@/lib/auth/rules/form-placeholders';
import { MIN_PASSWORD_LENGTH } from '@/lib/auth/rules/password-rules';
import { useSearchParams } from '@/platform/router';
import { Link } from '@/platform/router/link';

function ResetPasswordContent() {
  const token = useSearchParams().get('token');
  const {
    form,
    loading,
    success,
    error,
    turnstile,
    isFormDisabled,
    handleSubmit,
  } = useResetPasswordForm(token);

  if (!token) {
    return (
      <AuthLayout
        title="Nieprawidłowy link"
        description="Link resetowania hasła jest nieprawidłowy lub wygasł."
        icon={
          <div className="rounded-full bg-red-100 p-3 dark:bg-red-950/50">
            <AlertCircle className="h-8 w-8 text-red-600 dark:text-red-400" />
          </div>
        }
      >
        <Button asChild className="w-full">
          <Link href="/forgot-password">Wyślij nowy link resetowania</Link>
        </Button>
      </AuthLayout>
    );
  }

  if (success) {
    return (
      <AuthLayout
        title="Hasło zostało zmienione"
        description="Twoje hasło zostało pomyślnie zmienione. Możesz się teraz zalogować."
        icon={
          <div className="rounded-full bg-green-100 p-3 dark:bg-green-950/50">
            <CheckCircle className="h-8 w-8 text-green-600 dark:text-green-400" />
          </div>
        }
      >
        <p className="text-center text-sm text-muted-foreground">
          Przekierowywanie do strony logowania...
        </p>
      </AuthLayout>
    );
  }

  return (
    <AuthLayout
      title="Ustaw nowe hasło"
      description="Wprowadź nowe hasło dla swojego konta."
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="password">Nowe hasło</Label>
          <form.Field name="password">
            {(field) => (
              <PasswordInput
                id="password"
                placeholder={AUTH_PLACEHOLDERS.newPassword}
                autoComplete="new-password"
                value={field.state.value}
                onChange={field.handleChange}
                onBlur={field.handleBlur}
                required
                disabled={loading}
                minLength={MIN_PASSWORD_LENGTH}
              />
            )}
          </form.Field>
          <p className="text-xs text-muted-foreground">
            Minimum {MIN_PASSWORD_LENGTH} znaków
          </p>
          <form.Field name="password">
            {(field) => <FieldError errors={field.state.meta.errors} />}
          </form.Field>
        </div>

        <div className="space-y-2">
          <Label htmlFor="confirmPassword">Potwierdź hasło</Label>
          <form.Field name="confirmPassword">
            {(field) => (
              <PasswordInput
                id="confirmPassword"
                placeholder={AUTH_PLACEHOLDERS.confirmNewPassword}
                autoComplete="new-password"
                value={field.state.value}
                onChange={field.handleChange}
                onBlur={field.handleBlur}
                required
                disabled={loading}
                minLength={MIN_PASSWORD_LENGTH}
              />
            )}
          </form.Field>
          <form.Field name="confirmPassword">
            {(field) => <FieldError errors={field.state.meta.errors} />}
          </form.Field>
        </div>

        <AnimatedAlert show={Boolean(error)} variant="destructive">
          {error}
        </AnimatedAlert>

        <TurnstileField turnstile={turnstile} />

        <Button type="submit" className="w-full" disabled={isFormDisabled}>
          {loading ? 'Resetowanie...' : 'Zresetuj hasło'}
        </Button>

        <div className="text-center text-sm">
          <Link
            href="/login"
            className="font-medium text-primary hover:underline"
          >
            Wróć do logowania
          </Link>
        </div>
      </form>
    </AuthLayout>
  );
}

export default function ResetPasswordPage() {
  return (
    <Suspense fallback={<AuthLoading />}>
      <ResetPasswordContent />
    </Suspense>
  );
}
