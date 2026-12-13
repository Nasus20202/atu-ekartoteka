import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';

import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import ChargesPage from '@/pages/dashboard/charges/page';

describe('ChargesPage', () => {
  it('shows the heading and the empty state', async () => {
    mockApiFetch({
      '/api/charges/overview': { body: { apartments: [] } },
    });

    render(
      <MemoryRouter>
        <ChargesPage />
      </MemoryRouter>
    );

    expect(
      screen.getByRole('heading', { name: 'Naliczenia' })
    ).toBeInTheDocument();
    expect(
      await screen.findByText(
        'Nie znaleziono żadnych naliczeń dla Twoich mieszkań.'
      )
    ).toBeInTheDocument();
  });
});
