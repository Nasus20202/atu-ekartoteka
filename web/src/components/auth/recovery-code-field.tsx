import { useEffect, useRef } from 'react';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

/** Recovery codes are XXXX-XXXX-XXXX: 12 alphabet characters, dashes optional. */
const NORMALIZED_CODE_LENGTH = 12;

/** Strips formatting so typed and pasted codes compare equal. */
export function normalizeRecoveryCodeInput(value: string): string {
  return value.toUpperCase().replace(/[^A-Z0-9]/g, '');
}

interface RecoveryCodeFieldProps {
  value: string;
  onChange: (value: string) => void;
  onComplete?: () => void;
  disabled?: boolean;
  autoFocus?: boolean;
}

/**
 * A recovery code entry for the login second factor: one text input that
 * accepts the formatted code (XXXX-XXXX-XXXX) or the bare characters, and
 * fires `onComplete` once twelve characters are in, for auto-submitting.
 */
export function RecoveryCodeField({
  value,
  onChange,
  onComplete,
  disabled,
  autoFocus,
}: RecoveryCodeFieldProps) {
  const complete =
    normalizeRecoveryCodeInput(value).length === NORMALIZED_CODE_LENGTH;
  const wasComplete = useRef(false);

  useEffect(() => {
    if (complete && !wasComplete.current) onComplete?.();
    wasComplete.current = complete;
  }, [complete, onComplete]);

  return (
    <div className="flex flex-col items-center space-y-2">
      <Label htmlFor="recoveryCode">Kod odzyskiwania</Label>
      <Input
        id="recoveryCode"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        disabled={disabled}
        autoFocus={autoFocus}
        autoComplete="one-time-code"
        autoCapitalize="characters"
        autoCorrect="off"
        spellCheck={false}
        placeholder="XXXX-XXXX-XXXX"
        className="font-mono text-center uppercase tracking-widest"
      />
      <p className="text-center text-xs text-muted-foreground">
        Wprowadź kod odzyskiwania zapisany przy włączaniu 2FA.
      </p>
    </div>
  );
}
