import {
  context,
  propagation,
  ROOT_CONTEXT,
  type Span,
  trace,
} from '@opentelemetry/api';
import { FetchInstrumentation } from '@opentelemetry/browser-instrumentation/experimental/fetch';
import { WebVitalsInstrumentation } from '@opentelemetry/browser-instrumentation/experimental/web-vitals';
import { W3CTraceContextPropagator } from '@opentelemetry/core';
import { OTLPLogExporter } from '@opentelemetry/exporter-logs-otlp-proto';
import { OTLPTraceExporter } from '@opentelemetry/exporter-trace-otlp-proto';
import {
  BatchLogRecordProcessor,
  LoggerProvider,
  type LogRecordExporter,
} from '@opentelemetry/sdk-logs';
import {
  BatchSpanProcessor,
  type SpanExporter,
  TracerProvider,
} from '@opentelemetry/sdk-trace';
import type { AnyRouter } from '@tanstack/react-router';

import { PageContextManager } from '@/platform/telemetry/page-context-manager';
import {
  PAGE_SPAN_NAME,
  pageSpanName,
} from '@/platform/telemetry/page-span-name';

const TRACER_NAME = 'ekartoteka-web';
const EXPORT_DELAY_MS = 5000;
// The server refuses an export of more than 512 records.
const BATCH_SIZE = 256;
const QUEUE_SIZE = 1024;
const BATCH = {
  scheduledDelayMillis: EXPORT_DELAY_MS,
  maxExportBatchSize: BATCH_SIZE,
  maxQueueSize: QUEUE_SIZE,
};

interface Options {
  /** The announced endpoint, such as /api/telemetry. */
  endpoint: string;
  router: AnyRouter;
  traceExporter?: SpanExporter;
  logExporter?: LogRecordExporter;
}

function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/**
 * Traces every page view as one span with the page's API calls under it (the
 * server continues the trace), and records the web vitals. Returns a stop
 * function that flushes what is left.
 */
export function startBrowserTelemetry({
  endpoint,
  router,
  traceExporter,
  logExporter,
}: Options): () => Promise<void> {
  const tracesUrl = `${endpoint}/traces`;
  const logsUrl = `${endpoint}/logs`;
  const contextManager = new PageContextManager().enable();
  context.setGlobalContextManager(contextManager);
  propagation.setGlobalPropagator(new W3CTraceContextPropagator());
  const tracerProvider = new TracerProvider({
    spanProcessors: [
      new BatchSpanProcessor({
        ...BATCH,
        exporter: traceExporter ?? new OTLPTraceExporter({ url: tracesUrl }),
      }),
    ],
  });
  const loggerProvider = new LoggerProvider({
    processors: [
      new BatchLogRecordProcessor({
        ...BATCH,
        exporter: logExporter ?? new OTLPLogExporter({ url: logsUrl }),
      }),
    ],
  });
  trace.setGlobalTracerProvider(tracerProvider);

  // Only the app's own API: the server refuses spans of other URLs.
  const otherThanApi = new RegExp(
    `^(?!(${escapeRegExp(window.location.origin)})?/api/)`
  );
  // The exporters' own requests, as the absolute URLs the instrumentation sees.
  const exportUrls = [tracesUrl, logsUrl].map(
    (url) => new URL(url, document.baseURI).href
  );
  const fetches = new FetchInstrumentation({
    ignoreUrls: [otherThanApi, ...exportUrls],
  });
  fetches.enable({ tracerProvider });
  const vitals = new WebVitalsInstrumentation();
  vitals.enable({ loggerProvider });

  const tracer = tracerProvider.getTracer(TRACER_NAME);
  let page: Span | undefined;
  let pageName = PAGE_SPAN_NAME;
  const closePage = () => {
    page?.end();
    page = undefined;
    contextManager.setPage(ROOT_CONTEXT);
  };
  const openPage = () => {
    closePage();
    page = tracer.startSpan(pageName, {}, ROOT_CONTEXT);
    contextManager.setPage(trace.setSpan(ROOT_CONTEXT, page));
  };
  // Named from the target path when the navigation starts, so a page left
  // before its route resolves still carries the route.
  const nameAfterRoute = (pathname: string) => {
    const [, , route] = router.getMatchedRoutes(pathname);
    pageName = pageSpanName(route?.fullPath);
  };
  // The open page span ends before the flush, or it would be lost with the tab.
  const onHide = () => {
    closePage();
    void tracerProvider.forceFlush();
    void loggerProvider.forceFlush();
  };
  const onVisibility = () =>
    document.visibilityState === 'hidden' ? onHide() : openPage();

  nameAfterRoute(router.state.location.pathname);
  openPage();
  const unsubscribes = [
    router.subscribe('onBeforeNavigate', (event) => {
      if (event.pathChanged) {
        nameAfterRoute(event.toLocation.pathname);
        openPage();
      }
    }),
  ];
  document.addEventListener('visibilitychange', onVisibility);
  window.addEventListener('pagehide', onHide);

  return async () => {
    unsubscribes.forEach((unsubscribe) => unsubscribe());
    document.removeEventListener('visibilitychange', onVisibility);
    window.removeEventListener('pagehide', onHide);
    fetches.disable();
    vitals.disable();
    closePage();
    await Promise.all([tracerProvider.shutdown(), loggerProvider.shutdown()]);
    trace.disable();
    context.disable();
    propagation.disable();
  };
}
