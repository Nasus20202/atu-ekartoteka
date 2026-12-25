import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useRef, useState } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { TotpStep } from '@/pages/(auth)/login/totp-step';

// input-otp calls document.elementFromPoint for pointer handling, which jsdom
// does not implement.
document.elementFromPoint = vi.fn(() => null);

vi.mock('@/components/layout/auth-layout', () => ({
  AuthLayout: ({ children }: { children: React.ReactNode }) => (
    <div>{children}</div>
  ),
}));

type Form = React.ComponentProps<typeof TotpStep>['form'];

/** A minimal stand-in for the TanStack form the step receives. */
function stubForm(handleSubmit: () => void): Form {
  return {
    Field: ({
      children,
    }: {
      children: (field: {
        state: { value: string };
        handleChange: (value: string) => void;
      }) => React.ReactNode;
    }) =>
      children({
        state: { value: '' },
        handleChange: () => {},
      }),
    handleSubmit,
    setFieldValue: vi.fn(),
  } as unknown as Form;
}

function renderStep(
  props: Partial<React.ComponentProps<typeof TotpStep>> = {}
) {
  return render(
    <TotpStep
      form={stubForm(vi.fn())}
      loading={false}
      error=""
      isFormDisabled={false}
      handleSubmit={vi.fn()}
      onBack={vi.fn()}
      {...props}
    />
  );
}

const otpInput = () =>
  document.querySelector('input[autocomplete="one-time-code"]')!;

describe('TotpStep', () => {
  it('does not submit a code completed while the form is disabled', () => {
    // Five digits are already in; the sixth arrives while a request is in
    // flight, so the auto-submit must not fire a second time. The form stub
    // keeps a stable identity across renders: a recreated Field component
    // would remount the input and reset the library's previous-value tracking,
    // which would make this test pass without exercising the guard.
    function Harness() {
      const [code, setCode] = useState('12345');
      const submit = vi.fn();
      const stateRef = useRef({ value: code });
      stateRef.current.value = code;
      const formRef = useRef<Form | null>(null);
      if (!formRef.current) {
        formRef.current = {
          Field: ({
            children,
          }: {
            children: (field: {
              state: { value: string };
              handleChange: (value: string) => void;
            }) => React.ReactNode;
          }) =>
            children({
              state: { value: stateRef.current.value },
              handleChange: (next: string) => setCode(next),
            }),
          handleSubmit: submit,
          setFieldValue: vi.fn(),
        } as unknown as Form;
      }
      return (
        <>
          <TotpStep
            form={formRef.current}
            loading
            error=""
            isFormDisabled
            handleSubmit={vi.fn()}
            onBack={vi.fn()}
          />
          <output data-testid="submit-count">{submit.mock.calls.length}</output>
          <output data-testid="code">{code}</output>
        </>
      );
    }
    render(<Harness />);

    fireEvent.change(otpInput(), { target: { value: '123456' } });

    // The digit was accepted, so the auto-submit guard is what blocked the
    // second submission, not a swallowed input event.
    expect(screen.getByTestId('code')).toHaveTextContent('123456');
    expect(screen.getByTestId('submit-count')).toHaveTextContent('0');
  });

  it('shows the verification spinner while loading', () => {
    renderStep({ loading: true });

    expect(screen.getByText('Weryfikacja...')).toBeInTheDocument();
  });

  it('shows the error message', () => {
    renderStep({ error: 'Nieprawidłowy kod uwierzytelniający' });

    expect(
      screen.getByText('Nieprawidłowy kod uwierzytelniający')
    ).toBeInTheDocument();
  });

  it('goes back to the credentials step', async () => {
    const onBack = vi.fn();
    renderStep({ onBack });

    await userEvent.click(
      screen.getByRole('button', { name: 'Wróć do logowania' })
    );

    expect(onBack).toHaveBeenCalledTimes(1);
  });

  it('switches to the recovery code input and back, clearing the code', async () => {
    const setFieldValue = vi.fn();
    const form = { ...stubForm(vi.fn()), setFieldValue } as unknown as Form;
    renderStep({ form });

    await userEvent.click(
      screen.getByRole('button', { name: 'Użyj kodu odzyskiwania' })
    );

    expect(setFieldValue).toHaveBeenCalledWith('totpCode', '');
    const recoveryInput = screen.getByLabelText('Kod odzyskiwania');
    expect(recoveryInput).toBeInTheDocument();
    expect(screen.queryByText('Kod uwierzytelniający')).not.toBeInTheDocument();
    // The mode swap is animated, never abrupt.
    expect(
      recoveryInput.closest('[class*="animate-view-switch"]')
    ).not.toBeNull();

    await userEvent.click(
      screen.getByRole('button', {
        name: 'Użyj kodu z aplikacji uwierzytelniającej',
      })
    );

    const totpLabel = screen.getByText('Kod uwierzytelniający');
    expect(totpLabel).toBeInTheDocument();
    expect(totpLabel.closest('[class*="animate-view-switch"]')).not.toBeNull();
    expect(setFieldValue).toHaveBeenCalledTimes(2);
  });
});
