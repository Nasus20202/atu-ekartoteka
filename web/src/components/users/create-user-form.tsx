import { UserPlus } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { FieldError } from '@/components/ui/field-error';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select } from '@/components/ui/select';
import { ROLE_OPTIONS, STATUS_OPTIONS } from '@/components/users/constants';
import type { NewUserFormData } from '@/components/users/types';
import { useCreateUserForm } from '@/components/users/use-create-user-form';
import type { AccountStatus, UserRole } from '@/lib/auth/types/account';

interface Props {
  actionLoading: boolean;
  onCancel: () => void;
  onSubmit: (data: NewUserFormData) => void;
}

export function CreateUserForm({ actionLoading, onCancel, onSubmit }: Props) {
  const form = useCreateUserForm(onSubmit);

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.Field name="email">
        {(field) => (
          <div>
            <Label htmlFor="email">Email *</Label>
            <Input
              id="email"
              type="email"
              placeholder="email@example.com"
              value={field.state.value}
              onChange={(e) => field.handleChange(e.target.value)}
              onBlur={field.handleBlur}
              autoComplete="off"
            />
            <FieldError errors={field.state.meta.errors} />
          </div>
        )}
      </form.Field>
      <form.Field name="password">
        {(field) => (
          <div>
            <Label htmlFor="password">Hasło *</Label>
            <Input
              id="password"
              type="password"
              placeholder="Hasło"
              value={field.state.value}
              onChange={(e) => field.handleChange(e.target.value)}
              onBlur={field.handleBlur}
              autoComplete="new-password"
            />
            <FieldError errors={field.state.meta.errors} />
          </div>
        )}
      </form.Field>
      <form.Field name="name">
        {(field) => (
          <div>
            <Label htmlFor="name">Imię i nazwisko</Label>
            <Input
              id="name"
              placeholder="Jan Kowalski"
              value={field.state.value}
              onChange={(e) => field.handleChange(e.target.value)}
              onBlur={field.handleBlur}
            />
          </div>
        )}
      </form.Field>
      <form.Field name="role">
        {(field) => (
          <div>
            <Label htmlFor="role">Rola</Label>
            <Select
              id="role"
              value={field.state.value}
              options={ROLE_OPTIONS}
              onValueChange={(role) => field.handleChange(role as UserRole)}
            />
          </div>
        )}
      </form.Field>
      <form.Field name="status">
        {(field) => (
          <div>
            <Label htmlFor="status">Status</Label>
            <Select
              id="status"
              value={field.state.value}
              options={STATUS_OPTIONS}
              onValueChange={(status) =>
                field.handleChange(status as AccountStatus)
              }
            />
          </div>
        )}
      </form.Field>

      <div className="flex gap-2 pt-4">
        <Button type="submit" disabled={actionLoading} className="flex-1">
          <UserPlus className="mr-2 h-4 w-4" />
          Utwórz
        </Button>
        <Button
          type="button"
          variant="outline"
          onClick={onCancel}
          disabled={actionLoading}
        >
          Anuluj
        </Button>
      </div>
    </form>
  );
}
