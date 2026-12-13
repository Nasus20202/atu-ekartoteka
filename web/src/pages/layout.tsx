import { ConfirmProvider } from '@/components/providers/confirm-dialog';
import { QueryProvider } from '@/components/providers/query-provider';
import { SessionProvider } from '@/components/providers/session-provider';
import { ThemeProvider } from '@/components/providers/theme-provider';
import { AppFrame } from '@/platform/app/app-frame';

export default function RootLayout() {
  return (
    <QueryProvider>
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
