import type { LogRecordExporter } from '@opentelemetry/sdk-logs';
import type { ReadableSpan, SpanExporter } from '@opentelemetry/sdk-trace';
import type { AnyRouter } from '@tanstack/react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { startBrowserTelemetry } from '@/platform/telemetry/browser-telemetry';

const exporterUrls: string[] = [];
vi.mock('@opentelemetry/exporter-trace-otlp-proto', () => ({
  OTLPTraceExporter: class {
    constructor({ url }: { url: string }) {
      exporterUrls.push(url);
    }
    export = (_spans: unknown, done: (result: { code: number }) => void) =>
      done({ code: 0 });
    shutdown = async () => undefined;
    forceFlush = async () => undefined;
  },
}));
vi.mock('@opentelemetry/exporter-logs-otlp-proto', () => ({
  OTLPLogExporter: class {
    constructor({ url }: { url: string }) {
      exporterUrls.push(url);
    }
    export = (_logs: unknown, done: (result: { code: number }) => void) =>
      done({ code: 0 });
    shutdown = async () => undefined;
    forceFlush = async () => undefined;
  },
}));

interface NavigateEvent {
  pathChanged: boolean;
  toLocation: { pathname: string };
}
type Listener = (event: NavigateEvent) => void;

// Matches a pathname to the route pattern of the same name, as the router
// would for these static paths.
function fakeRouter(pathname: string) {
  const listeners: Record<string, Listener[]> = {};
  const router = {
    state: { location: { pathname } },
    getMatchedRoutes: (path: string) => [[], {}, { fullPath: path }],
    subscribe: (event: string, listener: Listener) => {
      (listeners[event] ??= []).push(listener);
      return () => undefined;
    },
  };
  const navigate = (to: string, pathChanged = true) =>
    listeners.onBeforeNavigate?.forEach((l) =>
      l({ pathChanged, toLocation: { pathname: to } })
    );
  return { router: router as unknown as AnyRouter, navigate };
}

function collectingExporter() {
  const spans: ReadableSpan[] = [];
  const exporter: SpanExporter = {
    export: (batch, done) => {
      spans.push(...batch);
      done({ code: 0 });
    },
    shutdown: async () => undefined,
  };
  return { spans, exporter };
}

// A fetch span ends once the response body has been read.
const bodyRead = () => new Promise((resolve) => setTimeout(resolve, 10));

const logExporter: LogRecordExporter = {
  export: (_logs, done) => done({ code: 0 }),
  shutdown: async () => undefined,
  forceFlush: async () => undefined,
};

describe('startBrowserTelemetry', () => {
  const realFetch = window.fetch;
  const network = vi.fn(
    async (..._args: Parameters<typeof fetch>) =>
      new Response('{}', { status: 200 })
  );
  beforeEach(() => {
    network.mockClear();
    window.fetch = network;
  });
  afterEach(() => {
    window.fetch = realFetch;
  });

  it('puts the API calls of a page under its page span and sends the trace header', async () => {
    const { spans, exporter } = collectingExporter();
    const { router, navigate } = fakeRouter('/dashboard');
    const stop = startBrowserTelemetry({
      endpoint: '/api/telemetry',
      router,
      traceExporter: exporter,
      logExporter,
    });

    await window.fetch('/api/dashboard/context');
    await window.fetch('/assets/logo.png');
    await window.fetch('/api/telemetry/traces', { method: 'POST' });
    await window.fetch('/api/telemetry/logs', { method: 'POST' });
    await bodyRead();
    navigate('/dashboard/charges/$year');
    await window.fetch('/api/charges/overview');
    await bodyRead();
    await stop();

    const names = spans.map((span) => span.name);
    expect(names).toEqual([
      'GET',
      'page /dashboard',
      'GET',
      'page /dashboard/charges/$year',
    ]);
    const [firstFetch, firstPage, secondFetch, secondPage] = spans;
    expect(firstFetch.parentSpanContext?.spanId).toBe(
      firstPage.spanContext().spanId
    );
    expect(secondFetch.parentSpanContext?.spanId).toBe(
      secondPage.spanContext().spanId
    );
    expect(secondPage.spanContext().traceId).not.toBe(
      firstPage.spanContext().traceId
    );
    const headers = new Headers(network.mock.calls[0][1]?.headers);
    expect(headers.get('traceparent')).toContain(
      firstPage.spanContext().traceId
    );
  });

  it('ends the open page span when the page is hidden', async () => {
    const { spans, exporter } = collectingExporter();
    const { router } = fakeRouter('/dashboard');
    const stop = startBrowserTelemetry({
      endpoint: '/api/telemetry',
      router,
      traceExporter: exporter,
      logExporter,
    });

    window.dispatchEvent(new PageTransitionEvent('pagehide'));
    await vi.waitFor(() =>
      expect(spans.map((span) => span.name)).toEqual(['page /dashboard'])
    );
    await stop();
  });

  it('names a page after its route as soon as the navigation starts', async () => {
    const { spans, exporter } = collectingExporter();
    const { router, navigate } = fakeRouter('/login');
    const stop = startBrowserTelemetry({
      endpoint: '/api/telemetry',
      router,
      traceExporter: exporter,
      logExporter,
    });

    navigate('/dashboard/');
    navigate('/privacy');
    await stop();

    expect(spans.map((span) => span.name)).toEqual([
      'page /login',
      'page /dashboard',
      'page /privacy',
    ]);
  });

  it('keeps the page span for a search change and opens a new one when the tab returns', async () => {
    const { spans, exporter } = collectingExporter();
    const { router, navigate } = fakeRouter('/dashboard');
    const stop = startBrowserTelemetry({
      endpoint: '/api/telemetry',
      router,
      traceExporter: exporter,
      logExporter,
    });

    navigate('/dashboard', false);
    Object.defineProperty(document, 'visibilityState', {
      configurable: true,
      value: 'hidden',
    });
    document.dispatchEvent(new Event('visibilitychange'));
    Object.defineProperty(document, 'visibilityState', {
      configurable: true,
      value: 'visible',
    });
    document.dispatchEvent(new Event('visibilitychange'));
    await stop();

    expect(spans.map((span) => span.name)).toEqual([
      'page /dashboard',
      'page /dashboard',
    ]);
    expect(spans[1].spanContext().traceId).not.toBe(
      spans[0].spanContext().traceId
    );
  });

  it('exports to the announced endpoint by default', async () => {
    const { router } = fakeRouter('/');
    const stop = startBrowserTelemetry({ endpoint: '/api/telemetry', router });
    await stop();

    expect(exporterUrls).toEqual([
      '/api/telemetry/traces',
      '/api/telemetry/logs',
    ]);
  });
});
