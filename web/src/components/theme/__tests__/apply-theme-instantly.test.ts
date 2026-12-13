import { afterEach, describe, expect, it, vi } from 'vitest';

import { applyThemeInstantly } from '@/components/theme/apply-theme-instantly';
const THEME_SWITCHING_CLASS = 'theme-switching';

describe('applyThemeInstantly', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('runs the update while transitions are suspended', () => {
    let suspendedDuringUpdate = false;

    applyThemeInstantly(() => {
      suspendedDuringUpdate = document.documentElement.classList.contains(
        THEME_SWITCHING_CLASS
      );
    });

    expect(suspendedDuringUpdate).toBe(true);
    expect(document.documentElement).not.toHaveClass(THEME_SWITCHING_CLASS);
  });

  it('commits the new styles before transitions come back', () => {
    const getComputedStyle = vi.spyOn(window, 'getComputedStyle');

    applyThemeInstantly(() => {});

    expect(getComputedStyle).toHaveBeenCalledWith(document.documentElement);
  });

  it('restores transitions when the update throws', () => {
    expect(() =>
      applyThemeInstantly(() => {
        throw new Error('boom');
      })
    ).toThrow('boom');

    expect(document.documentElement).not.toHaveClass(THEME_SWITCHING_CLASS);
  });
});
