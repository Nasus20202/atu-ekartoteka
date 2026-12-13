import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { FieldError } from '@/components/ui/field-error';

describe('FieldError', () => {
  it('shows the message of the first Standard Schema issue', () => {
    render(
      <FieldError
        errors={[{ code: 'custom', message: 'Zbyt krótkie' }, { message: 'x' }]}
      />
    );

    expect(screen.getByText('Zbyt krótkie')).toBeInTheDocument();
    expect(screen.queryByText('x')).not.toBeInTheDocument();
  });

  it('shows a plain message as it is', () => {
    render(<FieldError errors={['Wymagane']} />);

    expect(screen.getByText('Wymagane')).toBeInTheDocument();
  });

  it('renders nothing while the field has no error', () => {
    const { container } = render(<FieldError errors={[]} />);

    expect(container).toBeEmptyDOMElement();
  });

  it('renders nothing for an error without a message', () => {
    const { container } = render(
      <FieldError errors={[{ code: 'custom' }, '']} />
    );

    expect(container).toBeEmptyDOMElement();
  });
});
