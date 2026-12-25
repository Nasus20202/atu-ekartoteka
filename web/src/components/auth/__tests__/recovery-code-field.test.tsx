import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';

import {
  normalizeRecoveryCodeInput,
  RecoveryCodeField,
} from '@/components/auth/recovery-code-field';

describe('normalizeRecoveryCodeInput', () => {
  it('uppercases and strips dashes and spaces', () => {
    expect(normalizeRecoveryCodeInput('abcd-efgh-ijkl')).toBe('ABCDEFGHIJKL');
    expect(normalizeRecoveryCodeInput('ABCD EFGH IJKL')).toBe('ABCDEFGHIJKL');
    expect(normalizeRecoveryCodeInput('ABCDEFGHIJKL')).toBe('ABCDEFGHIJKL');
  });
});

describe('RecoveryCodeField', () => {
  it('fires onComplete when the twelfth character arrives', async () => {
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
      'ABCD-EFGH-IJK'
    );

    expect(onComplete).not.toHaveBeenCalled();

    await userEvent.type(screen.getByLabelText('Kod odzyskiwania'), 'L');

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
