import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';

import PrivacyLayout from '@/pages/privacy/layout';

describe('PrivacyLayout', () => {
  it('shows the content above the footer', () => {
    render(
      <MemoryRouter initialEntries={['/privacy']}>
        <Routes>
          <Route element={<PrivacyLayout />}>
            <Route path="/privacy" element={<p>polityka</p>} />
          </Route>
        </Routes>
      </MemoryRouter>
    );

    expect(
      screen
        .getByText('polityka')
        .compareDocumentPosition(screen.getByRole('contentinfo')) &
        Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy();
  });
});
