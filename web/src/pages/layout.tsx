import { ConfirmProvider } from '@/components/providers/confirm-dialog';
import { QueryProvider } from '@/components/providers/query-provider';
import { SessionProvider } from '@/components/providers/session-provider';
import { ThemeProvider } from '@/components/providers/theme-provider';
import { AppFrame } from '@/platform/app/app-frame';
import { DevTools } from '@/platform/devtools/dev-tools';

export default function RootLayout() {
  return (
    <QueryProvider>
      <DevTools />
      <SessionProvider>
        <ThemeProvider attribute="class" enableSystem={true}>
          <ConfirmProvider>
            <AppFrame />
          </ConfirmProvider>
        </ThemeProvider>
      </SessionProvider>
    </QueryProvider>
  );
}
