'use client';

import { Moon, Sun } from 'lucide-react';
import { useTheme } from 'next-themes';
import * as React from 'react';

import { applyThemeInstantly } from '@/components/theme/apply-theme-instantly';
import { Button } from '@/components/ui/button';

const REDUCED_MOTION_QUERY = '(prefers-reduced-motion: reduce)';

function canCrossFade() {
  return (
    typeof document.startViewTransition === 'function' &&
    !window.matchMedia(REDUCED_MOTION_QUERY).matches
  );
}

export function ThemeToggle() {
  const { theme, setTheme } = useTheme();

  const toggleTheme = () => {
    const applyNextTheme = () => setTheme(theme === 'dark' ? 'light' : 'dark');

    if (!canCrossFade()) {
      applyThemeInstantly(applyNextTheme);
      return;
    }
    document.startViewTransition(() => applyThemeInstantly(applyNextTheme));
  };

  return (
    <Button
      variant="ghost"
      size="icon"
      onClick={toggleTheme}
      className="transition-all duration-200 hover:rotate-12"
    >
      <Sun className="h-[1.2rem] w-[1.2rem] rotate-0 scale-100 transition-all duration-500 dark:-rotate-90 dark:scale-0" />
      <Moon className="absolute h-[1.2rem] w-[1.2rem] rotate-90 scale-0 transition-all duration-500 dark:rotate-0 dark:scale-100" />
      <span className="sr-only">Przełącz motyw</span>
    </Button>
  );
}
