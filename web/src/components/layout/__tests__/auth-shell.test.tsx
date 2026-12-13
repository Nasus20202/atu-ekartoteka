import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen } from '@testing-library/react';
import type { ReactElement } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { startAuthExit } from '@/components/layout/auth-exit';
import { AuthShell } from '@/components/layout/auth-shell';
import { usePathname } from '@/platform/router';

vi.mock('@/platform/router', () => ({ usePathname: vi.fn(() => '/login') }));

vi.mock('@/components/theme/theme-toggle', () => ({
  ThemeToggle: () => <button>Motyw</button>,
}));

function renderShell(ui: ReactElement) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const result = render(
    <QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>
  );
  return {
    ...result,
    rerender: (next: ReactElement) =>
      result.rerender(
        <QueryClientProvider client={queryClient}>{next}</QueryClientProvider>
      ),
  };
}

describe('AuthShell', () => {
  beforeEach(() => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json({ version: '0.12.0' }, { status: 200 }))
    );
  });
  it('ends with the footer in the page flow, after the content', async () => {
    renderShell(
      <AuthShell>
        <p>Formularz</p>
      </AuthShell>
    );

    const footer = screen.getByRole('contentinfo');
    const content = screen.getByText('Formularz').parentElement!;

    expect(await screen.findByText('v0.12.0')).toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'Polityka prywatności' })
    ).toHaveAttribute('href', '/privacy');
    expect(content).toHaveClass('flex-1');
    expect(content.compareDocumentPosition(footer)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING
    );
    expect(footer.closest('.fixed')).toBeNull();
  });

  it('renders the content, version and theme toggle', async () => {
    renderShell(
      <AuthShell>
        <p>Formularz</p>
      </AuthShell>
    );

    expect(screen.getByText('Formularz')).toBeInTheDocument();
    expect(await screen.findByText('v0.12.0')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Motyw' })).toBeInTheDocument();
  });

  it('renders a decorative skyline behind the content', () => {
    renderShell(<AuthShell>treść</AuthShell>);

    expect(screen.getByTestId('auth-skyline')).toHaveAttribute(
      'aria-hidden',
      'true'
    );
  });

  it('lowers the skyline when the user signs in and raises it on the next page', () => {
    const { rerender } = renderShell(<AuthShell>treść</AuthShell>);
    const skyline = screen.getByTestId('auth-skyline');
    expect(skyline).not.toHaveClass('translate-y-full');

    act(() => startAuthExit());
    expect(skyline).toHaveClass('translate-y-full');

    vi.mocked(usePathname).mockReturnValue('/change-password');
    rerender(<AuthShell>treść</AuthShell>);
    expect(skyline).not.toHaveClass('translate-y-full');
  });

  it('keeps the same skyline element while the page content changes', () => {
    const { rerender } = renderShell(<AuthShell>pierwsza</AuthShell>);
    const skyline = screen.getByTestId('auth-skyline');

    rerender(<AuthShell>druga</AuthShell>);

    expect(screen.getByTestId('auth-skyline')).toBe(skyline);
  });
});
