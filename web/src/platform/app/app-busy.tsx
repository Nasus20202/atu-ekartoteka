const APP_BUSY_ATTRIBUTE = 'data-app-busy';

interface AppBusyProps {
  /** What the page is waiting for, for whoever reads the marker */
  reason: 'session' | 'guard' | 'redirect';
}

/**
 * Rendered while the app does not know yet what this address shows: the
 * session is still being read, a guard is waiting for the account, or the
 * visitor is about to be sent elsewhere. It shows nothing, so nobody sees a
 * part of a page they may not open; the attribute tells a caller that waits
 * for the page (the E2E harness, `e2e/utils/page/wait-for-settled-page.ts`) that
 * the page is not there yet.
 */
export function AppBusy({ reason }: AppBusyProps) {
  return <div hidden {...{ [APP_BUSY_ATTRIBUTE]: reason }} />;
}
