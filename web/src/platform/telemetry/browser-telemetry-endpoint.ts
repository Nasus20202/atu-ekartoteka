/** The meta tag the server adds to the page head when it forwards browser telemetry. */
const BROWSER_TELEMETRY_META = 'browser-telemetry';

/** Where to send browser telemetry, or null when the server does not take it. */
export function browserTelemetryEndpoint(
  doc: Document = document
): string | null {
  const meta = doc.querySelector<HTMLMetaElement>(
    `meta[name="${BROWSER_TELEMETRY_META}"]`
  );
  return meta?.content || null;
}
