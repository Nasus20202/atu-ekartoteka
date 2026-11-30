import packageJson from '@/../package.json';
import { AppLicenceButton } from '@/components/account/app-licence-button';
import { PrivacyLink } from '@/components/privacy/privacy-link';

/**
 * Ends every page in the normal flow, so it sits at the bottom of a short page
 * and under the content of a long one and never covers anything. The version
 * is on the left and the policy link on the right. The copyright sits in the
 * middle on wider screens and on its own centred line on a phone.
 */
export function AppFooter() {
  return (
    <footer className="print:hidden relative z-10 flex min-h-11 flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 pb-[env(safe-area-inset-bottom)] text-xs sm:px-6">
      <p className="text-muted-foreground/60">v{packageJson.version}</p>
      <div className="order-last w-full text-center sm:order-none sm:w-auto sm:flex-1">
        <AppLicenceButton />
      </div>
      <PrivacyLink />
    </footer>
  );
}
