import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ThemeProvider, useTheme } from '@/platform/theme';

let systemDark = false;
let mediaListener: ((event: { matches: boolean }) => void) | null = null;

function Probe() {
  const { theme, resolvedTheme, systemTheme, themes, setTheme } = useTheme();
  return (
    <>
      <p>
        {theme}|{resolvedTheme}|{systemTheme ?? '-'}|{themes.join(',')}
      </p>
      <button onClick={() => setTheme('dark')}>dark</button>
      <button onClick={() => setTheme('system')}>system</button>
    </>
  );
}

const root = () => document.documentElement;

describe('ThemeProvider', () => {
  beforeEach(() => {
    systemDark = false;
    mediaListener = null;
    localStorage.clear();
    root().className = '';
    root().style.colorScheme = '';
    window.matchMedia = vi.fn((query: string) => ({
      matches: systemDark,
      media: query,
      addListener: (listener: typeof mediaListener) => {
        mediaListener = listener;
      },
      removeListener: () => {
        mediaListener = null;
      },
    })) as never;
  });

  afterEach(() => vi.useRealTimers());

  it('follows the system preference by default', () => {
    systemDark = true;
    render(
      <ThemeProvider attribute="class" enableSystem>
        <Probe />
      </ThemeProvider>
    );

    expect(
      screen.getByText('system|dark|dark|light,dark,system')
    ).toBeVisible();
    expect(root()).toHaveClass('dark');
    expect(root().style.colorScheme).toBe('dark');
  });

  it('applies and stores a chosen theme', async () => {
    render(
      <ThemeProvider>
        <Probe />
      </ThemeProvider>
    );
    expect(root()).toHaveClass('light');

    await userEvent.click(screen.getByText('dark'));

    expect(root()).toHaveClass('dark');
    expect(root()).not.toHaveClass('light');
    expect(localStorage.getItem('theme')).toBe('dark');
    expect(screen.getByText('dark|dark|light|light,dark,system')).toBeVisible();
  });

  it('starts from the stored theme', () => {
    localStorage.setItem('theme', 'dark');
    render(
      <ThemeProvider>
        <Probe />
      </ThemeProvider>
    );

    expect(root()).toHaveClass('dark');
  });

  it('reacts to a change of the system preference only in system mode', async () => {
    render(
      <ThemeProvider>
        <Probe />
      </ThemeProvider>
    );

    systemDark = true;
    act(() => mediaListener?.({ matches: true }));
    expect(root()).toHaveClass('dark');

    await userEvent.click(screen.getByText('dark'));
    systemDark = false;
    act(() => mediaListener?.({ matches: false }));
    expect(root()).toHaveClass('dark');

    await userEvent.click(screen.getByText('system'));
    expect(root()).toHaveClass('light');
  });

  it('follows a change made in another tab', () => {
    render(
      <ThemeProvider>
        <Probe />
      </ThemeProvider>
    );

    act(() => {
      window.dispatchEvent(
        new StorageEvent('storage', { key: 'theme', newValue: 'dark' })
      );
    });
    expect(root()).toHaveClass('dark');

    act(() => {
      window.dispatchEvent(
        new StorageEvent('storage', { key: 'other', newValue: 'light' })
      );
      window.dispatchEvent(
        new StorageEvent('storage', { key: 'theme', newValue: null })
      );
    });
    expect(screen.getByText(/^system\|/)).toBeVisible();
  });

  it('suspends transitions while the theme changes', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    render(
      <ThemeProvider disableTransitionOnChange>
        <Probe />
      </ThemeProvider>
    );
    const blockers = () =>
      [...document.head.querySelectorAll('style')].filter((style) =>
        style.textContent?.includes('transition:none!important')
      );

    expect(blockers().length).toBeGreaterThan(0);
    act(() => void vi.advanceTimersByTime(5));
    expect(blockers()).toHaveLength(0);
  });

  it('works without system themes and when storage is refused', async () => {
    const getItem = vi
      .spyOn(Storage.prototype, 'getItem')
      .mockImplementation(() => {
        throw new Error('denied');
      });
    const setItem = vi
      .spyOn(Storage.prototype, 'setItem')
      .mockImplementation(() => {
        throw new Error('denied');
      });

    render(
      <ThemeProvider enableSystem={false}>
        <Probe />
      </ThemeProvider>
    );
    expect(screen.getByText('light|light|-|light,dark')).toBeVisible();

    await userEvent.click(screen.getByText('dark'));
    expect(root()).toHaveClass('dark');

    getItem.mockRestore();
    setItem.mockRestore();
  });

  it('keeps a custom theme name off the colour scheme', () => {
    localStorage.setItem('theme', 'sepia');
    render(
      <ThemeProvider>
        <Probe />
      </ThemeProvider>
    );

    expect(root()).toHaveClass('sepia');
    expect(root().style.colorScheme).toBe('');
  });

  it('gives a harmless value outside a provider', async () => {
    render(<Probe />);

    await userEvent.click(screen.getByText('dark'));

    expect(screen.getByText('||-|')).toBeVisible();
  });
});
