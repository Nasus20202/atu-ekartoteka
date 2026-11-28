import { flushSync } from 'react-dom';

export const THEME_SWITCHING_CLASS = 'theme-switching';

/**
 * Applies a theme change with every CSS transition suspended. Reading a
 * computed style commits the new colours while transitions are off, so none
 * of them starts once the class is removed.
 */
export function applyThemeInstantly(update: () => void) {
  const root = document.documentElement;
  root.classList.add(THEME_SWITCHING_CLASS);
  try {
    flushSync(update);
    void window.getComputedStyle(root).transitionDuration;
  } finally {
    root.classList.remove(THEME_SWITCHING_CLASS);
  }
}
