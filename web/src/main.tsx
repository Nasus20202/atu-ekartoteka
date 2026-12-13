import '@/fonts/fonts.css';
import '@/pages/globals.css';

import { RouterProvider } from '@tanstack/react-router';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { createAppRouter } from '@/pages/router';
import { reloadOnceOnChunkError } from '@/platform/app/chunk-reload';
import { browserTelemetryEndpoint } from '@/platform/telemetry/browser-telemetry-endpoint';

reloadOnceOnChunkError();

const router = createAppRouter();

// Loaded only when the server forwards browser telemetry, so the SDK stays out of the main bundle.
const telemetryEndpoint = browserTelemetryEndpoint();
if (telemetryEndpoint) {
  void import('@/platform/telemetry/browser-telemetry').then(
    ({ startBrowserTelemetry }) =>
      startBrowserTelemetry({ endpoint: telemetryEndpoint, router })
  );
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>
);
