import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { RecoveryCodeField } from '@/components/auth/recovery-code-field';

describe('RecoveryCodeField', () => {
  it('accepts lowercase input with dashes and fires onComplete at twelve characters', async () => {
    const onComplete = vi.fn();
    function Harness() {
      const [value, setValue] = useState('');
      return (
        <RecoveryCodeField
          value={value}
          onChange={setValue}
          onComplete={onComplete}
        />
      );
    }
    render(<Harness />);

    const input = screen.getByLabelText('Kod odzyskiwania');
    await userEvent.type(input, 'abcd-efgh-ijk');

    expect(onComplete).not.toHaveBeenCalled();

    await userEvent.type(input, 'l');

    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it('accepts the bare characters without dashes', async () => {
    const onComplete = vi.fn();
    function Harness() {
      const [value, setValue] = useState('');
      return (
        <RecoveryCodeField
          value={value}
          onChange={setValue}
          onComplete={onComplete}
        />
      );
    }
    render(<Harness />);

    await userEvent.type(
      screen.getByLabelText('Kod odzyskiwania'),
      'abcdefghijkl'
    );

    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it('does not fire again when typing past twelve characters', async () => {
    const onComplete = vi.fn();
    function Harness() {
      const [value, setValue] = useState('');
      return (
        <RecoveryCodeField
          value={value}
          onChange={setValue}
          onComplete={onComplete}
        />
      );
    }
    render(<Harness />);

    const input = screen.getByLabelText('Kod odzyskiwania');
    await userEvent.type(input, 'ABCDEFGHIJKL');
    expect(onComplete).toHaveBeenCalledTimes(1);

    await userEvent.type(input, 'M');
    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it('passes disabled to the input', () => {
    render(<RecoveryCodeField value="" onChange={() => {}} disabled />);

    expect(screen.getByLabelText('Kod odzyskiwania')).toBeDisabled();
  });
});
