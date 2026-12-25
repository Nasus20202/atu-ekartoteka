import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { TotpCodeField } from '@/components/auth/totp-code-field';

// input-otp calls document.elementFromPoint for pointer handling, which jsdom
// does not implement.
beforeAll(() => {
  document.elementFromPoint = vi.fn(() => null);
});

describe('TotpCodeField', () => {
  it('renders six slots', () => {
    render(<TotpCodeField value="" onChange={() => {}} />);
    const slots = document.querySelectorAll('[data-slot]');
    expect(slots.length).toBe(6);
  });

  it('renders the label and hint', () => {
    render(<TotpCodeField value="" onChange={() => {}} />);
    expect(screen.getByText('Kod uwierzytelniający')).toBeInTheDocument();
    expect(screen.getByText(/Wprowadź 6-cyfrowy kod/)).toBeInTheDocument();
  });

  it('calls onChange as digits are entered', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<TotpCodeField value="" onChange={onChange} />);

    const input = document.querySelector('input')!;
    await user.type(input, '1');
    expect(onChange).toHaveBeenCalled();
  });

  it('calls onComplete when the sixth digit is entered', async () => {
    const user = userEvent.setup();
    const onComplete = vi.fn();
    let value = '';
    const onChange = (v: string) => {
      value = v;
    };

    const { rerender } = render(
      <TotpCodeField
        value={value}
        onChange={onChange}
        onComplete={onComplete}
      />
    );

    const input = document.querySelector('input')!;
    for (const digit of '123456') {
      await user.type(input, digit);
      rerender(
        <TotpCodeField
          value={value}
          onChange={onChange}
          onComplete={onComplete}
        />
      );
    }
    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it('does not call onComplete for fewer than six digits', async () => {
    const user = userEvent.setup();
    const onComplete = vi.fn();
    render(
      <TotpCodeField value="" onChange={() => {}} onComplete={onComplete} />
    );

    const input = document.querySelector('input')!;
    await user.type(input, '12345');
    expect(onComplete).not.toHaveBeenCalled();
  });

  it('supports centered layout', () => {
    const { container } = render(
      <TotpCodeField value="" onChange={() => {}} centered />
    );
    expect(container.firstChild).toHaveClass('items-center');
  });

  it('passes disabled to the input', () => {
    render(<TotpCodeField value="" onChange={() => {}} disabled />);
    const input = document.querySelector('input')!;
    expect(input).toBeDisabled();
  });

  it('renders a custom label and hint', () => {
    render(
      <TotpCodeField
        value=""
        onChange={() => {}}
        label="Custom label"
        hint="Custom hint"
      />
    );
    expect(screen.getByText('Custom label')).toBeInTheDocument();
    expect(screen.getByText('Custom hint')).toBeInTheDocument();
  });
});
