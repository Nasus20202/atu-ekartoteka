import { signInStore } from './google/store';
import { mailStore } from './mail/store';
import { otlpStores } from './otlp/store';
import { checkStore } from './turnstile/verify';

/** What each store holds; the pages poll it to know when to reload. */
export function summarize() {
  return {
    mail: mailStore.summary(),
    google: signInStore.summary(),
    turnstile: checkStore.summary(),
    traces: otlpStores.traces.summary(),
    metrics: otlpStores.metrics.summary(),
    logs: otlpStores.logs.summary(),
  };
}

export type Summary = ReturnType<typeof summarize>;
