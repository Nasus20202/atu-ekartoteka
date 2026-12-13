import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { mockSetTheme } = vi.hoisted(() => ({ mockSetTheme: vi.fn() }));

vi.mock('@/platform/theme', () => ({
  useTheme: () => ({ theme: 'light', setTheme: mockSetTheme }),
}));

import { ThemeToggle } from '@/components/theme/theme-toggle';

const preferReducedMotion = (matches: boolean) =>
  vi.spyOn(window, 'matchMedia').mockReturnValue({ matches } as MediaQueryList);

describe('ThemeToggle cross-fade', () => {
  const startViewTransition = vi.fn((update: () => void) => {
    update();
    return {} as ViewTransition;
  });

  beforeEach(() => {
    vi.clearAllMocks();
    document.startViewTransition =
      startViewTransition as unknown as Document['startViewTransition'];
  });

  afterEach(() => {
    Reflect.deleteProperty(document, 'startViewTransition');
    vi.restoreAllMocks();
  });

  it('switches the theme inside a view transition', async () => {
    preferReducedMotion(false);
    render(<ThemeToggle />);

    await userEvent.click(screen.getByRole('button'));

    expect(startViewTransition).toHaveBeenCalledOnce();
    expect(mockSetTheme).toHaveBeenCalledWith('dark');
  });

  it('switches at once when the user prefers reduced motion', async () => {
    preferReducedMotion(true);
    render(<ThemeToggle />);

    await userEvent.click(screen.getByRole('button'));

    expect(startViewTransition).not.toHaveBeenCalled();
    expect(mockSetTheme).toHaveBeenCalledWith('dark');
  });

  it('switches at once without the View Transitions API', async () => {
    Reflect.deleteProperty(document, 'startViewTransition');
    render(<ThemeToggle />);

    await userEvent.click(screen.getByRole('button'));

    expect(mockSetTheme).toHaveBeenCalledWith('dark');
  });
});
