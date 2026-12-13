import { useForm, useStore } from '@tanstack/react-form';
import { useState } from 'react';

import { AuthLayout } from '@/components/layout/auth-layout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { FieldError } from '@/components/ui/field-error';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { MIN_PASSWORD_LENGTH } from '@/lib/auth/rules/password-rules';
import { newPasswordSchema } from '@/lib/auth/validation/password-schemas';
import {
  GENERIC_ERROR_MESSAGE,
  getErrorMessage,
} from '@/lib/shared/utils/error-message';
import { updateProfile } from '@/mutations/account/profile';
import { useRouter } from '@/platform/router';
import { useSession } from '@/platform/session';

const DASHBOARD_PATH = '/dashboard';

export default function ChangePasswordPage() {
  const router = useRouter();
  const { update } = useSession();
  const [error, setError] = useState('');

  const form = useForm({
    defaultValues: { password: '', confirmPassword: '' },
    validators: { onSubmit: newPasswordSchema },
    onSubmit: async ({ value }) => {
      setError('');

      try {
        const result = await updateProfile({ newPassword: value.password });

        if (!result.ok) {
          throw new Error(result.error || 'Wystąpił błąd');
        }

        // The server re-reads the cleared flag and re-issues the session
        await update();
        router.replace(DASHBOARD_PATH);
      } catch (err) {
        setError(getErrorMessage(err, GENERIC_ERROR_MESSAGE));
      }
    },
  });
  const loading = useStore(form.store, (state) => state.isSubmitting);

  return (
    <AuthLayout
      title="Ustaw nowe hasło"
      description="Musisz ustawić nowe hasło przed kontynuowaniem."
    >
      <form
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
        className="space-y-4"
      >
        <div className="space-y-2">
          <Label htmlFor="newPassword">Nowe hasło</Label>
          <form.Field name="password">
            {(field) => (
              <Input
                id="newPassword"
                type="password"
                placeholder={`Minimum ${MIN_PASSWORD_LENGTH} znaków`}
                value={field.state.value}
                onChange={(e) => field.handleChange(e.target.value)}
                onBlur={field.handleBlur}
                required
                disabled={loading}
                minLength={MIN_PASSWORD_LENGTH}
              />
            )}
          </form.Field>
          <form.Field name="password">
            {(field) => <FieldError errors={field.state.meta.errors} />}
          </form.Field>
        </div>

        <div className="space-y-2">
          <Label htmlFor="confirmPassword">Potwierdź nowe hasło</Label>
          <form.Field name="confirmPassword">
            {(field) => (
              <Input
                id="confirmPassword"
                type="password"
                placeholder="Powtórz hasło"
                value={field.state.value}
                onChange={(e) => field.handleChange(e.target.value)}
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

        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        <Button type="submit" className="w-full" disabled={loading}>
          {loading ? 'Zapisywanie...' : 'Ustaw hasło'}
        </Button>
      </form>
    </AuthLayout>
  );
}
