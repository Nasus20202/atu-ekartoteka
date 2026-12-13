import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react';

const COLOR_SCHEMES = ['light', 'dark'];
const DARK_QUERY = '(prefers-color-scheme: dark)';
const SYSTEM_THEME = 'system';
const NO_TRANSITION_CSS =
  '*{-webkit-transition:none!important;-moz-transition:none!important;-o-transition:none!important;-ms-transition:none!important;transition:none!important}';

/** Where the chosen theme is stored; changing it resets everyone's choice. */
const THEME_STORAGE_KEY = 'theme';

export interface ThemeContextValue {
  /** The chosen theme: `light`, `dark` or `system` */
  theme?: string;
  setTheme: (theme: string) => void;
  /** `light` or `dark`: the system preference when the choice is `system` */
  resolvedTheme?: string;
  themes: string[];
  systemTheme?: 'light' | 'dark';
}

export interface ThemeProviderProps {
  children: ReactNode;
  /** Only `class` is supported: the theme is a class on `<html>` */
  attribute?: 'class';
  enableSystem?: boolean;
  disableTransitionOnChange?: boolean;
  defaultTheme?: string;
}

const ThemeContext = createContext<ThemeContextValue | undefined>(undefined);
const FALLBACK: ThemeContextValue = { setTheme: () => {}, themes: [] };

function readStored(fallback?: string): string | undefined {
  let stored: string | undefined;
  try {
    stored = localStorage.getItem(THEME_STORAGE_KEY) || undefined;
  } catch {
    // Storage is refused: the default applies
  }
  return stored || fallback;
}

function systemThemeOf(media: Pick<MediaQueryList, 'matches'>) {
  return media.matches ? 'dark' : 'light';
}

function suspendTransitions() {
  const style = document.createElement('style');
  style.appendChild(document.createTextNode(NO_TRANSITION_CSS));
  document.head.appendChild(style);

  return () => {
    // Forces a restyle, so the change is committed while transitions are off
    void window.getComputedStyle(document.body);
    setTimeout(() => document.head.removeChild(style), 1);
  };
}

/**
 * The provider of `next-themes` for the options this app uses. The script in
 * `index.html` sets the class before the first paint; this keeps it in step
 * with the choice, the system preference and other tabs.
 */
export function ThemeProvider({
  children,
  enableSystem = true,
  disableTransitionOnChange = false,
  defaultTheme = enableSystem ? SYSTEM_THEME : 'light',
}: ThemeProviderProps) {
  const [theme, setThemeState] = useState(() => readStored(defaultTheme));
  const [systemTheme, setSystemTheme] = useState<'light' | 'dark'>();

  const applyTheme = useCallback(
    (next: string | undefined) => {
      if (!next) return;
      const resolved =
        next === SYSTEM_THEME && enableSystem
          ? systemThemeOf(window.matchMedia(DARK_QUERY))
          : next;
      const restore = disableTransitionOnChange ? suspendTransitions() : null;
      const root = document.documentElement;

      root.classList.remove(...COLOR_SCHEMES);
      root.classList.add(resolved);

      const fallback = COLOR_SCHEMES.includes(defaultTheme) ? defaultTheme : '';
      root.style.colorScheme = COLOR_SCHEMES.includes(resolved)
        ? resolved
        : fallback;

      restore?.();
    },
    [enableSystem, disableTransitionOnChange, defaultTheme]
  );

  const setTheme = useCallback((next: string) => {
    setThemeState(next);
    try {
      localStorage.setItem(THEME_STORAGE_KEY, next);
    } catch {
      // Storage is refused: the choice lasts for this page only
    }
  }, []);

  useEffect(() => {
    const media = window.matchMedia(DARK_QUERY);
    const handle = (event: Pick<MediaQueryList, 'matches'>) => {
      setSystemTheme(systemThemeOf(event));
      if (theme === SYSTEM_THEME && enableSystem) applyTheme(SYSTEM_THEME);
    };
    media.addListener(handle);
    handle(media);
    return () => media.removeListener(handle);
  }, [theme, enableSystem, applyTheme]);

  useEffect(() => {
    const handle = (event: StorageEvent) => {
      if (event.key === THEME_STORAGE_KEY) {
        setTheme(event.newValue || defaultTheme);
      }
    };
    window.addEventListener('storage', handle);
    return () => window.removeEventListener('storage', handle);
  }, [setTheme, defaultTheme]);

  useEffect(() => {
    applyTheme(theme);
  }, [theme, applyTheme]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      setTheme,
      resolvedTheme: theme === SYSTEM_THEME ? systemTheme : theme,
      themes: enableSystem ? [...COLOR_SCHEMES, SYSTEM_THEME] : COLOR_SCHEMES,
      systemTheme: enableSystem ? systemTheme : undefined,
    }),
    [theme, setTheme, systemTheme, enableSystem]
  );

  return (
    <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
  );
}

export function useTheme(): ThemeContextValue {
  return useContext(ThemeContext) ?? FALLBACK;
}
