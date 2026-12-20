import type { ButtonHTMLAttributes } from 'react';

const VARIANTS = {
  primary: 'bg-primary text-primary-foreground hover:bg-primary/90',
  outline: 'border hover:bg-muted',
  danger: 'border text-failed hover:bg-muted',
};

interface Props extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'className'
> {
  variant?: keyof typeof VARIANTS;
}

export function Button({
  variant = 'outline',
  type = 'button',
  ...props
}: Props) {
  return (
    <button
      type={type}
      className={`h-9 cursor-pointer justify-self-start rounded-md px-4 font-medium whitespace-nowrap shadow-xs transition-colors ${VARIANTS[variant]}`}
      {...props}
    />
  );
}
