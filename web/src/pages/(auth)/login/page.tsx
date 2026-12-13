import { Loader2 } from 'lucide-react';
import { Suspense, useEffect, useRef, useState } from 'react';

import { AuthLoading } from '@/components/auth/auth-loading';
import { GoogleSignInSlot } from '@/components/auth/google-sign-in';
import { TurnstileField } from '@/components/auth/turnstile-field';
import { useLoginTarget } from '@/components/auth/use-login-target';
import { startAuthExit } from '@/components/layout/auth-exit';
import { AuthLayout } from '@/components/layout/auth-layout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { useTurnstile } from '@/hooks/use-turnstile';
import { AUTH_PLACEHOLDERS } from '@/lib/auth/rules/form-placeholders';
import { CHANGE_PASSWORD_PATH } from '@/lib/auth/rules/password-change-paths';
import { clearApiData } from '@/platform/api/api-keys';
import { AppBusy } from '@/platform/app/app-busy';
import { useHomePath } from '@/platform/guards/use-account';
import { useRouter, useSearchParams } from '@/platform/router';
import { Link } from '@/platform/router/link';
import { signIn, signInWithGoogle, useSession } from '@/platform/session';

/** The Google callback sends the browser here with this error after a refused or failed sign-in. */
const GOOGLE_FAILED_ERROR = 'AccessDenied';
const GOOGLE_FAILED_MESSAGE =
  'Logowanie przez Google nie powiodło się. Spróbuj ponownie.';

function LoginForm() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const turnstile = useTurnstile();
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

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      // Nothing read for an earlier user of this tab may decide where to go
      await clearApiData();
      const result = await signIn({
        email,
        password,
        turnstileToken: turnstile.token,
      });

      if (result.ok) {
        startAuthExit();
      } else {
        setError(result.error);
      }
    } finally {
      setLoading(false);
      // Reset Turnstile token after any login attempt (success or failure)
      turnstile.reset();
    }
  };

  const isFormDisabled = loading || turnstile.isPending;

  return (
    <>
      {/* Until the session is read it is not known whether the form stays */}
      {status === 'loading' && <AppBusy reason="session" />}
      {signedIn && <AppBusy reason="redirect" />}
      <AuthLayout
        title="ATU Ekartoteka"
        description="Wprowadź dane logowania, aby uzyskać dostęp do konta"
      >
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              placeholder={AUTH_PLACEHOLDERS.email}
              autoComplete="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <Label htmlFor="password">Hasło</Label>
              <Link
                href="/forgot-password"
                className="text-xs font-medium text-primary hover:underline"
              >
                Przywracanie hasła
              </Link>
            </div>
            <PasswordInput
              id="password"
              placeholder={AUTH_PLACEHOLDERS.password}
              autoComplete="current-password"
              required
              value={password}
              onChange={setPassword}
            />
          </div>

          {resetSuccess && (
            <Alert className="bg-green-50 dark:bg-green-950/30 border-green-200 dark:border-green-900">
              <AlertDescription className="text-green-800 dark:text-green-400">
                Hasło zostało zmienione. Możesz się teraz zalogować.
              </AlertDescription>
            </Alert>
          )}

          <AnimatedAlert show={Boolean(error)} variant="destructive">
            {error}
          </AnimatedAlert>

          {googleFailed && !error && (
            <Alert variant="destructive">
              <AlertDescription>{GOOGLE_FAILED_MESSAGE}</AlertDescription>
            </Alert>
          )}

          <TurnstileField turnstile={turnstile} />

          <Button type="submit" className="w-full" disabled={isFormDisabled}>
            {loading ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                Logowanie...
              </>
            ) : (
              'Zaloguj się'
            )}
          </Button>

          <GoogleSignInSlot onClick={handleGoogleSignIn} />

          <div className="text-center text-sm">
            <span className="text-muted-foreground">Nie masz konta? </span>
            <Link
              href="/register"
              className="font-medium text-primary hover:underline"
            >
              Zarejestruj się
            </Link>
          </div>
        </form>
      </AuthLayout>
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
