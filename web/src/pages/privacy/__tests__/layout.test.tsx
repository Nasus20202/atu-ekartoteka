import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import PrivacyLayout from '@/pages/privacy/layout';
import {
  lazyPage,
  renderSegmentsAt,
  treeWith,
} from '@/platform/router/__tests__/segment-tree';

describe('PrivacyLayout', () => {
  it('shows the content above the footer', async () => {
    await renderSegmentsAt(
      '/privacy',
      treeWith([
        {
          path: 'privacy',
          Layout: PrivacyLayout,
          page: lazyPage(() => <p>polityka</p>),
        },
      ])
    );

    expect(
      screen
        .getByText('polityka')
        .compareDocumentPosition(screen.getByRole('contentinfo')) &
        Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy();
  });
});
