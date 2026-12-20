import {
  GOOGLE_LOGIN_EMAIL_PARAM,
  GOOGLE_LOGIN_NAME_PARAM,
} from '../../google/login-params';
import { INPUT_CLASS } from '../components/field';

export function IdentityFields() {
  return (
    <>
      <label className="grid gap-1.5 font-medium">
        Email
        <input
          className={INPUT_CLASS}
          type="email"
          name={GOOGLE_LOGIN_EMAIL_PARAM}
          required
          autoFocus
        />
      </label>
      <label className="grid gap-1.5 font-medium">
        Name (optional)
        <input
          className={INPUT_CLASS}
          type="text"
          name={GOOGLE_LOGIN_NAME_PARAM}
        />
      </label>
    </>
  );
}
