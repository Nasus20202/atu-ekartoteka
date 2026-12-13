import { useForm, useStore } from '@tanstack/react-form';
import { type FormEvent, useState } from 'react';

import { passwordChangeSchema } from '@/lib/account/validation/password-change-schema';
import { logger } from '@/lib/platform/logging/logger';
import { updateProfile } from '@/mutations/account/profile';
import { useRouter } from '@/platform/router';

const SAVE_FAILED_MESSAGE = 'Nie udało się zaktualizować profilu';
const SAVE_ERROR_MESSAGE = 'Wystąpił błąd podczas aktualizacji profilu';

interface ProfileValues {
  name: string;
  currentPassword: string;
  newPassword: string;
  confirmPassword: string;
}

/** Form state and submit handling for the profile page. */
export function useProfileForm(initialName: string | null) {
  const router = useRouter();
  const [success, setSuccess] = useState(false);
  const [serverError, setServerError] = useState('');

  const form = useForm({
    defaultValues: {
      name: initialName || '',
      currentPassword: '',
      newPassword: '',
      confirmPassword: '',
    } satisfies ProfileValues,
    validators: { onSubmit: passwordChangeSchema },
    onSubmit: async ({ value, formApi }) => {
      setSuccess(false);
      setServerError('');

      try {
        const body: {
          name?: string;
          currentPassword?: string;
          newPassword?: string;
        } = {};

        if (value.name) {
          body.name = value.name;
        }

        if (value.newPassword && value.currentPassword) {
          body.currentPassword = value.currentPassword;
          body.newPassword = value.newPassword;
        }

        const result = await updateProfile(body);

        if (result.ok) {
          setSuccess(true);
          formApi.setFieldValue('currentPassword', '');
          formApi.setFieldValue('newPassword', '');
          formApi.setFieldValue('confirmPassword', '');
          router.refresh();
        } else {
          setServerError(result.error || SAVE_FAILED_MESSAGE);
        }
      } catch (error) {
        logger.error({ error }, 'Failed to update profile');
        setServerError(SAVE_ERROR_MESSAGE);
      }
    },
  });

  const loading = useStore(form.store, (state) => state.isSubmitting);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void form.handleSubmit();
  }

  return { form, loading, success, serverError, handleSubmit };
}
