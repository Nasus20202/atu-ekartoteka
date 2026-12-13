import { cn } from '@/lib/shared/utils';

interface FieldErrorProps {
  /** Errors TanStack Form keeps for one field: Standard Schema issues or plain messages. */
  errors: unknown[];
  className?: string;
}

function messageOf(error: unknown): string | null {
  if (typeof error === 'string') return error || null;
  if (error && typeof error === 'object' && 'message' in error) {
    return typeof error.message === 'string' ? error.message : null;
  }
  return null;
}

/** The first validation message of a field, or nothing while it is valid. */
export function FieldError({ errors, className }: FieldErrorProps) {
  const message = messageOf(errors[0]);
  if (!message) return null;

  return <p className={cn('text-sm text-destructive', className)}>{message}</p>;
}
