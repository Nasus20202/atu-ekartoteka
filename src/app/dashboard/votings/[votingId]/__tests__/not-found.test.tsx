import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import NotFound from '@/app/dashboard/votings/[votingId]/not-found';

describe('tenant voting not-found page', () => {
  it('explains that the voting does not exist', () => {
    render(<NotFound />);

    expect(
      screen.getByRole('heading', { name: 'Głosowanie nie znalezione' })
    ).toBeInTheDocument();
    expect(screen.getByText(/Nie ma takiego głosowania/)).toBeVisible();
  });

  it('links back to the tenant votings list without nesting a button', () => {
    render(<NotFound />);

    const link = screen.getByRole('link', { name: 'Powrót do głosowań' });

    expect(link).toHaveAttribute('href', '/dashboard/votings');
    expect(link.querySelector('button')).toBeNull();
  });
});
