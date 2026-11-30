import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import packageJson from '@/../package.json';
import { AppFooter } from '@/components/layout/app-footer';

describe('AppFooter', () => {
  it('shows the version on the left, the copyright in the middle and the policy link on the right, wrapping the copyright on a phone', () => {
    render(<AppFooter />);

    const footer = screen.getByRole('contentinfo');
    const version = screen.getByText(`v${packageJson.version}`);
    const copyright = screen.getByRole('button', { name: /©/ });
    const link = screen.getByRole('link', { name: 'Polityka prywatności' });

    expect(footer).toHaveClass('flex', 'flex-wrap');
    expect(footer.firstElementChild).toBe(version);
    expect(footer.children[1]).toContainElement(copyright);
    expect(footer.lastElementChild).toContainElement(link);
    expect(link).toHaveAttribute('href', '/privacy');
  });

  it('keeps the policy link legible and 44 px tall, and the version quieter', () => {
    render(<AppFooter />);

    expect(screen.getByRole('link')).toHaveClass(
      'text-muted-foreground',
      'min-h-11',
      'hover:underline'
    );
    expect(screen.getByText(/^v\d/)).toHaveClass('text-muted-foreground/60');
  });

  it('opens the licence notices from the copyright button', async () => {
    const user = userEvent.setup();
    render(<AppFooter />);

    await user.click(screen.getByRole('button', { name: /©/ }));

    expect(
      await screen.findByRole('dialog', { name: 'ATU Ekartoteka' })
    ).toBeVisible();
    expect(
      screen.getByRole('link', { name: 'Pełna strona z licencjami' })
    ).toHaveAttribute('href', '/licenses');
  });

  it('is part of the page flow, not fixed to the screen', () => {
    render(<AppFooter />);

    expect(screen.getByRole('contentinfo')).not.toHaveClass(
      'fixed',
      'absolute'
    );
  });

  it('keeps clear of the home indicator on a phone', () => {
    render(<AppFooter />);

    expect(screen.getByRole('contentinfo').className).toContain(
      'pb-[env(safe-area-inset-bottom)]'
    );
  });
});
