import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import SettingsPage from '@/pages/admin/settings/page';

vi.mock('@/components/settings/settings-section', () => ({
  SettingsSection: () => <div>settings-loaded</div>,
}));

describe('SettingsPage', () => {
  it('renders the header and the form section', () => {
    render(<SettingsPage />);

    expect(screen.getByText('Ustawienia')).toBeInTheDocument();
    expect(screen.getByText('settings-loaded')).toBeInTheDocument();
  });
});
