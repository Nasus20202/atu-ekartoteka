import { OTPInput, OTPInputContext } from 'input-otp';
import * as React from 'react';

import { cn } from '@/lib/shared/utils';

function InputOTP({
  className,
  containerClassName,
  ...props
}: React.ComponentPropsWithoutRef<typeof OTPInput> & {
  containerClassName?: string;
}) {
  return (
    <OTPInput
      containerClassName={cn(
        'flex items-center gap-1.5 has-[:disabled]:opacity-50 sm:gap-2',
        containerClassName
      )}
      className={cn('disabled:cursor-not-allowed', className)}
      {...props}
    />
  );
}

function InputOTPGroup({
  className,
  ...props
}: React.ComponentPropsWithoutRef<'div'>) {
  return (
    <div
      className={cn('flex items-center gap-1.5 sm:gap-2', className)}
      {...props}
    />
  );
}

function InputOTPSlot({
  index,
  className,
  ...props
}: React.ComponentPropsWithoutRef<'div'> & { index: number }) {
  const inputOTPContext = React.useContext(OTPInputContext);
  const slot = inputOTPContext?.slots?.[index];
  const { char, hasFakeCaret, isActive } = slot ?? {};

  return (
    <div
      data-slot={index}
      className={cn(
        'relative flex h-10 w-9 items-center justify-center rounded-md border border-input bg-background text-base font-mono font-semibold shadow-sm transition-all sm:h-12 sm:w-11 sm:text-lg',
        isActive && 'z-10 border-primary ring-2 ring-primary/30',
        className
      )}
      {...props}
    >
      {char}
      {hasFakeCaret && (
        <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <div className="h-5 w-px animate-caret-blink bg-foreground duration-1000" />
        </div>
      )}
    </div>
  );
}

function InputOTPSeparator({
  ...props
}: React.ComponentPropsWithoutRef<'div'>) {
  return (
    <div role="separator" className="text-muted-foreground" {...props}>
      −
    </div>
  );
}

export { InputOTP, InputOTPGroup, InputOTPSeparator, InputOTPSlot };
