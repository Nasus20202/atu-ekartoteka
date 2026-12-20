import type { TurnstileCheck } from '../../turnstile/verify';
import { DataTable } from '../components/data-table';
import { Page } from '../components/page';
import { Toolbar } from '../components/toolbar';
import { formatDateTime } from '../lib/format';
import { useLive } from '../lib/use-live';

const FAILING_SITE_KEY = '2x00000000000000000000AB';

export function TurnstilePage() {
  const { data, online } = useLive<TurnstileCheck[]>(
    'turnstile',
    '/turnstile/checks'
  );
  return (
    <>
      <Toolbar title="Turnstile" online={online} />
      <Page>
        <p className="text-muted-foreground max-w-prose">
          Cloudflare’s dummy token and the E2E test token pass, any other token
          is refused. To try a refusal in the app, set{' '}
          <code className="text-foreground wrap-anywhere">
            TURNSTILE_SITE_KEY
          </code>{' '}
          to{' '}
          <code className="text-foreground wrap-anywhere">
            {FAILING_SITE_KEY}
          </code>
          .
        </p>
        <DataTable
          title="Recent checks"
          columns={[
            { label: 'Time' },
            { label: 'Result' },
            { label: 'Token', wraps: true },
          ]}
          rows={data?.map((check) => [
            formatDateTime(check.timeMs),
            check.success ? (
              <span className="text-passed">✓ Passed</span>
            ) : (
              <span className="text-failed">✕ Refused</span>
            ),
            check.token,
          ])}
          emptyText="The app has not verified a token yet."
        />
      </Page>
    </>
  );
}
