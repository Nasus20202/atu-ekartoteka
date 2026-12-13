import {
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from '@/components/ui/dialog';
import { CreateUserForm } from '@/components/users/create-user-form';
import type { NewUserFormData } from '@/components/users/types';

interface CreateUserDialogProps {
  actionLoading: boolean;
  onCancel: () => void;
  onSubmit: (data: NewUserFormData) => void;
  open: boolean;
}

/** The form is mounted with the content, so every opening starts empty. */
export function CreateUserDialog({
  actionLoading,
  onCancel,
  onSubmit,
  open,
}: CreateUserDialogProps) {
  return (
    <Dialog
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) onCancel();
      }}
    >
      <DialogContent className="max-w-md gap-0 p-0 sm:p-0">
        <CardHeader>
          <DialogTitle asChild>
            <CardTitle>Dodaj nowego użytkownika</CardTitle>
          </DialogTitle>
          <DialogDescription asChild>
            <CardDescription>
              Wypełnij formularz aby utworzyć nowe konto użytkownika
            </CardDescription>
          </DialogDescription>
        </CardHeader>
        <CardContent>
          <CreateUserForm
            actionLoading={actionLoading}
            onCancel={onCancel}
            onSubmit={onSubmit}
          />
        </CardContent>
      </DialogContent>
    </Dialog>
  );
}
