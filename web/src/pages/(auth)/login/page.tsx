import { Suspense, useEffect, useRef } from 'react';

import { AuthLoading } from '@/components/auth/auth-loading';
import { useLoginTarget } from '@/components/auth/use-login-target';
import { useSignInForm } from '@/components/auth/use-sign-in-form';
import { ViewTransition } from '@/components/ui/view-transition';
import { CHANGE_PASSWORD_PATH } from '@/lib/auth/rules/password-change-paths';
import { CredentialsStep } from '@/pages/(auth)/login/credentials-step';
import { TotpStep } from '@/pages/(auth)/login/totp-step';
import { AppBusy } from '@/platform/app/app-busy';
import { useHomePath } from '@/platform/guards/use-account';
import { useRouter, useSearchParams } from '@/platform/router';
import { signInWithGoogle, useSession } from '@/platform/session';

/** The Google callback sends the browser here with this error after a refused or failed sign-in. */
const GOOGLE_FAILED_ERROR = 'AccessDenied';

function LoginForm() {
  const signInForm = useSignInForm();
  const { totpRequired, resetTotp } = signInForm;
  const router = useRouter();
  const searchParams = useSearchParams();
  const { status, data: session } = useSession();
  const { requested, target } = useLoginTarget();

  const resetSuccess = searchParams.get('reset') === 'success';
  const googleFailed = searchParams.get('error') === GOOGLE_FAILED_ERROR;

  // A signed-in visitor leaves once, whether the session was already there or
  // the form has just created it: for the page that asked for the sign-in, or
  // for the home of the role, which is known once the account is read. A user
  // who must change the password goes straight to the change page.
  const signedIn = status === 'authenticated';
  const mustChange = Boolean(session?.user.mustChangePassword);
  const home = useHomePath(signedIn && !mustChange && !requested);
  const destination = !signedIn
    ? null
    : mustChange
      ? CHANGE_PASSWORD_PATH
      : (requested ?? home);
  const left = useRef(false);

  useEffect(() => {
    if (!destination || left.current) return;
    left.current = true;
    router.push(destination);
  }, [destination, router]);

  const handleGoogleSignIn = () => {
    signInWithGoogle(target);
  };

  const step = totpRequired ? 'totp' : 'credentials';

  return (
    <>
      {/* Until the session is read it is not known whether the form stays */}
      {status === 'loading' && <AppBusy reason="session" />}
      {signedIn && <AppBusy reason="redirect" />}
      <ViewTransition view={step} className="w-full max-w-md min-w-0">
        {totpRequired ? (
          <TotpStep
            form={signInForm.form}
            loading={signInForm.loading}
            error={signInForm.error}
            isFormDisabled={signInForm.isFormDisabled}
            handleSubmit={signInForm.handleSubmit}
            onBack={resetTotp}
          />
        ) : (
          <CredentialsStep
            form={signInForm.form}
            loading={signInForm.loading}
            error={signInForm.error}
            turnstile={signInForm.turnstile}
            isFormDisabled={signInForm.isFormDisabled}
            handleSubmit={signInForm.handleSubmit}
            onGoogleSignIn={handleGoogleSignIn}
            resetSuccess={resetSuccess}
            googleFailed={googleFailed}
          />
        )}
      </ViewTransition>
    </>
  );
}

export default function LoginPage() {
  return (
    <Suspense fallback={<AuthLoading />}>
      <LoginForm />
    </Suspense>
  );
}
