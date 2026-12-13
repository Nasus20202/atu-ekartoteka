import { Save } from 'lucide-react';

import { useProfileForm } from '@/components/account/use-profile-form';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import { FieldError } from '@/components/ui/field-error';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { AuthMethod } from '@/lib/auth/types/account';
import { useRouter } from '@/platform/router';

type ProfileFormProps = {
  initialName: string | null;
  authMethod: AuthMethod;
};

export function ProfileForm({ initialName, authMethod }: ProfileFormProps) {
  const router = useRouter();
  const { form, loading, success, serverError, handleSubmit } =
    useProfileForm(initialName);

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <AnimatedAlert
        show={success}
        className="rounded-md border-transparent bg-green-50 p-4 text-green-800 dark:bg-green-950 dark:text-green-200"
      >
        Profil został zaktualizowany
      </AnimatedAlert>

      {/* Name Section */}
      <div className="space-y-4">
        <div>
          <Label htmlFor="name">Imię i nazwisko</Label>
          <form.Field name="name">
            {(field) => (
              <Input
                id="name"
                placeholder="Imię i nazwisko"
                value={field.state.value}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            )}
          </form.Field>
        </div>
      </div>

      {/* Password Section */}
      {authMethod === AuthMethod.CREDENTIALS ? (
        <div className="space-y-4">
          <div>
            <Label htmlFor="currentPassword">Obecne hasło</Label>
            <form.Field name="currentPassword">
              {(field) => (
                <PasswordInput
                  id="currentPassword"
                  placeholder="Hasło"
                  value={field.state.value}
                  onChange={field.handleChange}
                />
              )}
            </form.Field>
            <form.Field name="currentPassword">
              {(field) => <FieldError errors={field.state.meta.errors} />}
            </form.Field>
          </div>

          <div>
            <Label htmlFor="newPassword">Nowe hasło</Label>
            <form.Field name="newPassword">
              {(field) => (
                <PasswordInput
                  id="newPassword"
                  placeholder="Nowe hasło"
                  value={field.state.value}
                  onChange={field.handleChange}
                />
              )}
            </form.Field>
            <form.Field name="newPassword">
              {(field) => <FieldError errors={field.state.meta.errors} />}
            </form.Field>
          </div>

          <div>
            <Label htmlFor="confirmPassword">Potwierdź nowe hasło</Label>
            <form.Field name="confirmPassword">
              {(field) => (
                <Input
                  id="confirmPassword"
                  type="password"
                  placeholder="Potwierdź nowe hasło"
                  value={field.state.value}
                  onChange={(e) => field.handleChange(e.target.value)}
                />
              )}
            </form.Field>
            <form.Field name="confirmPassword">
              {(field) => <FieldError errors={field.state.meta.errors} />}
            </form.Field>
          </div>

          {serverError && <p className="text-sm text-red-600">{serverError}</p>}

          <p className="text-sm text-muted-foreground">
            Pozostaw puste, aby nie zmieniać hasła
          </p>
        </div>
      ) : (
        <div className="space-y-4">
          <div className="rounded-md bg-blue-50 p-4 text-sm text-blue-800 dark:bg-blue-950 dark:text-blue-200">
            <p className="font-medium">
              Użytkownik zalogowany przez{' '}
              {authMethod.charAt(0).toUpperCase() +
                authMethod.slice(1).toLowerCase()}
            </p>
          </div>
        </div>
      )}

      <div className="flex gap-4">
        <Button type="submit" disabled={loading}>
          <Save className="mr-2 h-4 w-4" />
          {loading ? 'Zapisywanie...' : 'Zapisz zmiany'}
        </Button>
        <Button
          type="button"
          variant="outline"
          onClick={() => router.back()}
          disabled={loading}
        >
          Anuluj
        </Button>
      </div>
    </form>
  );
}
