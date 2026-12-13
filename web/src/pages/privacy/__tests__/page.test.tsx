import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import PrivacyPage from '@/pages/privacy/page';

vi.mock('@/components/privacy/privacy-policy-section', () => ({
  PrivacyPolicySection: () => <div>policy</div>,
}));

describe('PrivacyPage', () => {
  it('wraps the policy in a page with a main landmark', () => {
    render(<PrivacyPage />);

    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(screen.getByText('policy')).toBeInTheDocument();
  });
});
