import type { FormEvent } from 'react';

import {
  GOOGLE_LOGIN_EMAIL_PARAM,
  GOOGLE_LOGIN_NAME_PARAM,
} from '../../google/login-params';
import type { GoogleState } from '../../google/store';
import { Button } from '../components/button';
import { DataTable } from '../components/data-table';
import { Page } from '../components/page';
import { Toolbar } from '../components/toolbar';
import { formatDateTime } from '../lib/format';
import { useLive, useMockMutation } from '../lib/use-live';
import { IdentityFields } from './identity-fields';

const IDENTITY_URL = '/google/identity';
const SOURCE_LABELS = { queue: 'Queued', form: 'Sign-in form' } as const;

export function GooglePage() {
  const { data, online } = useLive<GoogleState>('google', IDENTITY_URL);
  const { mutate: queueIdentity } = useMockMutation((fields: FormData) => ({
    url: IDENTITY_URL,
    method: 'POST',
    body: JSON.stringify({
      email: fields.get(GOOGLE_LOGIN_EMAIL_PARAM),
      name: fields.get(GOOGLE_LOGIN_NAME_PARAM),
    }),
  }));
  const { mutate: unqueue } = useMockMutation(() => ({
    url: IDENTITY_URL,
    method: 'DELETE',
  }));

  const queue = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = event.currentTarget;
    queueIdentity(new FormData(form), { onSuccess: () => form.reset() });
  };

  return (
    <>
      <Toolbar title="Google sign-in" online={online} />
      <Page>
        <div className="grid items-start gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]">
          <form
            className="grid gap-4 rounded-xl border p-6 shadow-sm"
            onSubmit={queue}
          >
            <h2 className="text-base font-semibold">Next sign-in</h2>
            {data?.queued ? (
              <div className="grid gap-2">
                <p className="wrap-anywhere">
                  <strong>{data.queued.email}</strong> signs in next, without
                  the form.
                </p>
                <Button onClick={() => unqueue()}>Cancel</Button>
              </div>
            ) : (
              <p className="text-muted-foreground">
                The app’s Google button opens a form that asks who signs in.
                Queue an account here to skip it once.
              </p>
            )}
            <IdentityFields />
            <Button type="submit" variant="primary">
              Queue account
            </Button>
          </form>
          <DataTable
            title="Recent sign-ins"
            columns={[
              { label: 'Time' },
              { label: 'Account', wraps: true },
              { label: 'Name', wraps: true },
              { label: 'Chosen by' },
            ]}
            rows={data?.signIns.map((signIn) => [
              formatDateTime(signIn.timeMs),
              signIn.email,
              signIn.name,
              SOURCE_LABELS[signIn.source],
            ])}
            emptyText="Nobody has signed in yet."
          />
        </div>
      </Page>
    </>
  );
}
