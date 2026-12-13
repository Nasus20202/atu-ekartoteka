import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { AppFooter } from '@/components/layout/app-footer';

function renderFooter() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <AppFooter />
    </QueryClientProvider>
  );
}

describe('AppFooter', () => {
  beforeEach(() => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json({ version: '0.12.0' }, { status: 200 }))
    );
  });

  it('shows the version from the API on the left and the policy link on the right', async () => {
    renderFooter();

    const version = await screen.findByText('v0.12.0');
    const footer = screen.getByRole('contentinfo');
    const link = screen.getByRole('link', { name: 'Polityka prywatności' });

    expect(footer).toHaveClass('justify-between');
    expect(footer.firstElementChild).toBe(version);
    expect(footer.lastElementChild).toBe(link);
    expect(link).toHaveAttribute('href', '/privacy');
    expect(fetch).toHaveBeenCalledWith('/api/version');
  });

  it('keeps the link legible and 44 px tall, and the version quieter', async () => {
    renderFooter();

    expect(await screen.findByText('v0.12.0')).toBeInTheDocument();
    expect(screen.getByRole('link')).toHaveClass(
      'text-muted-foreground',
      'min-h-11',
      'hover:underline'
    );
    expect(screen.getByText(/^v\d/)).toHaveClass('text-muted-foreground/60');
  });

  it('is part of the page flow, not fixed to the screen', () => {
    renderFooter();

    expect(screen.getByRole('contentinfo')).not.toHaveClass(
      'fixed',
      'absolute'
    );
  });

  it('keeps clear of the home indicator on a phone', () => {
    renderFooter();

    expect(screen.getByRole('contentinfo').className).toContain(
      'pb-[env(safe-area-inset-bottom)]'
    );
  });
});
