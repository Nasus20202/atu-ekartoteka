import {
  GOOGLE_LOGIN_EMAIL_PARAM,
  GOOGLE_LOGIN_NAME_PARAM,
} from '../../google/login-params';
import { Button } from '../components/button';
import { IdentityFields } from './identity-fields';

const FORM_PARAMS = [GOOGLE_LOGIN_EMAIL_PARAM, GOOGLE_LOGIN_NAME_PARAM];

/** Shown to the browser the app sent to Google when no identity is queued. */
export function SignInForm() {
  // The original authorization request goes along with the form
  const request = [...new URLSearchParams(window.location.search)].filter(
    ([name]) => !FORM_PARAMS.includes(name)
  );
  return (
    <main className="mx-auto grid max-w-md gap-4 px-4 py-16">
      <h1 className="text-2xl font-semibold tracking-tight">
        Mock Google sign-in
      </h1>
      <p className="text-muted-foreground">
        Local development only. No Google account is involved.
      </p>
      <form
        className="grid gap-4 rounded-xl border p-6 shadow-sm"
        method="get"
        action="/google/authorize"
      >
        {request.map(([name, value]) => (
          <input key={name} type="hidden" name={name} value={value} />
        ))}
        <IdentityFields />
        <Button type="submit" variant="primary">
          Continue
        </Button>
      </form>
    </main>
  );
}
