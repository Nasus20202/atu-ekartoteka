import { useForm } from '@tanstack/react-form';

import { createEmptyNewUserData } from '@/components/users/constants';
import type { NewUserFormData } from '@/components/users/types';
import { createUserSchema } from '@/lib/users/validation/create-user-schema';

/** Fields of the create-user dialog; `onSubmit` only gets values that pass the schema. */
export function useCreateUserForm(onSubmit: (data: NewUserFormData) => void) {
  return useForm({
    defaultValues: createEmptyNewUserData(),
    validators: { onSubmit: createUserSchema },
    onSubmit: ({ value }) => {
      onSubmit(value);
    },
  });
}
