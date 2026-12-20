import { Link } from '@tanstack/react-router';

import { Page } from './components/page';
import { plural } from './lib/format';
import { useSummary } from './lib/use-live';

export function OverviewPage() {
  const { summary, online } = useSummary();
  const cards = [
    {
      to: '/inbox/{-$id}',
      title: 'Inbox',
      text: 'Mail the app sent over SMTP.',
      stored: summary && plural(summary.mail.count, 'message'),
    },
    {
      to: '/google',
      title: 'Google sign-in',
      text: 'Choose who signs in next and see who did.',
      stored: summary && plural(summary.google.count, 'sign-in'),
    },
    {
      to: '/turnstile',
      title: 'Turnstile',
      text: 'Captcha tokens the app asked to verify.',
      stored: summary && plural(summary.turnstile.count, 'check'),
    },
    {
      to: '/telemetry',
      title: 'Telemetry',
      text: 'Traces, logs and metrics the app exported.',
      stored:
        summary &&
        plural(
          summary.traces.count + summary.logs.count + summary.metrics.count,
          'export'
        ),
    },
  ] as const;
  return (
    <Page>
      <h1 className="text-2xl font-semibold tracking-tight">Mock services</h1>
      {!online && (
        <p role="status" className="text-failed">
          Cannot reach the mock server.
        </p>
      )}
      <ul className="grid gap-4 sm:grid-cols-2">
        {cards.map(({ to, title, text, stored }) => (
          <li key={to} className="grid">
            <Link
              to={to}
              className="hover:border-primary grid content-start gap-2 rounded-xl border p-6 shadow-sm transition hover:shadow-md"
            >
              <span className="flex items-baseline justify-between gap-4">
                <h2 className="text-base font-semibold">{title}</h2>
                <span className="font-medium tabular-nums">
                  {stored ?? '–'}
                </span>
              </span>
              <p className="text-muted-foreground">{text}</p>
            </Link>
          </li>
        ))}
      </ul>
    </Page>
  );
}
