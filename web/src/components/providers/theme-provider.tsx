import { ThemeProvider as NextThemesProvider } from '@/platform/theme';

type ThemeProviderProps = Parameters<typeof NextThemesProvider>[0];

export function ThemeProvider({ children, ...props }: ThemeProviderProps) {
  return (
    <NextThemesProvider {...props} disableTransitionOnChange>
      {children}
    </NextThemesProvider>
  );
}
