import { REGEXP_ONLY_DIGITS } from 'input-otp';

import {
  InputOTP,
  InputOTPGroup,
  InputOTPSlot,
} from '@/components/ui/input-otp';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/shared/utils';

interface TotpCodeFieldProps {
  id?: string;
  value: string;
  onChange: (value: string) => void;
  onComplete?: () => void;
  disabled?: boolean;
  label?: string;
  hint?: string;
  centered?: boolean;
  autoFocus?: boolean;
}

/**
 * A 6-digit TOTP code input rendered as six separate slots with a blinking
 * caret, numeric keyboard on mobile, and one-time-code autofill. `onComplete`
 * fires when the sixth digit is entered, for auto-submitting forms.
 */
export function TotpCodeField({
  id = 'totpCode',
  value,
  onChange,
  onComplete,
  disabled,
  label = 'Kod uwierzytelniający',
  hint = 'Wprowadź 6-cyfrowy kod z aplikacji uwierzytelniającej.',
  centered = false,
  autoFocus = false,
}: TotpCodeFieldProps) {
  return (
    <div className={cn('space-y-2', centered && 'flex flex-col items-center')}>
      <Label htmlFor={id}>{label}</Label>
      <InputOTP
        id={id}
        maxLength={6}
        pattern={REGEXP_ONLY_DIGITS}
        inputMode="numeric"
        autoComplete="one-time-code"
        value={value}
        onChange={onChange}
        onComplete={onComplete}
        disabled={disabled}
        autoFocus={autoFocus}
        containerClassName="motion-safe:animate-fade-in"
      >
        <InputOTPGroup>
          <InputOTPSlot index={0} />
          <InputOTPSlot index={1} />
          <InputOTPSlot index={2} />
          <InputOTPSlot index={3} />
          <InputOTPSlot index={4} />
          <InputOTPSlot index={5} />
        </InputOTPGroup>
      </InputOTP>
      {hint && (
        <p
          className={cn(
            'text-xs text-muted-foreground',
            centered && 'text-center'
          )}
        >
          {hint}
        </p>
      )}
    </div>
  );
}
