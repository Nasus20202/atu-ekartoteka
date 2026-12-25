import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import {
  InputOTP,
  InputOTPGroup,
  InputOTPSeparator,
  InputOTPSlot,
} from '@/components/ui/input-otp';

// input-otp calls document.elementFromPoint for pointer handling, which jsdom
// does not implement.
document.elementFromPoint = vi.fn(() => null);

describe('InputOTPSlot', () => {
  it('renders without a surrounding InputOTP context', () => {
    render(
      <div>
        <InputOTPSlot index={0} />
      </div>
    );

    expect(document.querySelector('[data-slot="0"]')).toBeInTheDocument();
  });
});

describe('InputOTPSeparator', () => {
  it('renders a separator between groups', () => {
    render(
      <InputOTP maxLength={6} value="" onChange={() => {}}>
        <InputOTPGroup>
          <InputOTPSlot index={0} />
        </InputOTPGroup>
        <InputOTPSeparator />
        <InputOTPGroup>
          <InputOTPSlot index={1} />
        </InputOTPGroup>
      </InputOTP>
    );

    expect(screen.getByRole('separator')).toBeInTheDocument();
  });
});
