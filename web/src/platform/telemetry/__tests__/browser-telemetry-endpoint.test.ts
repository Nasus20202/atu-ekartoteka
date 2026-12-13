import { describe, expect, it } from 'vitest';

import { browserTelemetryEndpoint } from '@/platform/telemetry/browser-telemetry-endpoint';

// The name the server's page head uses (internal/platform/webshell/head.go).
const BROWSER_TELEMETRY_META = 'browser-telemetry';

describe('browserTelemetryEndpoint', () => {
  it('reads the endpoint the server announced', () => {
    const doc = document.implementation.createHTMLDocument();
    doc.head.innerHTML = `<meta name="${BROWSER_TELEMETRY_META}" content="/api/telemetry"/>`;
    expect(browserTelemetryEndpoint(doc)).toBe('/api/telemetry');
  });

  it('is null when the server does not take telemetry', () => {
    expect(
      browserTelemetryEndpoint(document.implementation.createHTMLDocument())
    ).toBeNull();
  });
});
