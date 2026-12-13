/**
 * Where the e2e servers listen and how the tests reach them. The Playwright
 * config and the test helpers both import from here, so a port or host is
 * changed in one place.
 *
 * E2E_SLOT (default 0) lets several runs share one machine: every port moves
 * by 10 per slot, and the databases get a `_s<slot>` suffix (database-urls.ts).
 */

const SLOT_PORT_STEP = 10;
const SLOT_PATTERN = /^\d+$/;

function parseSlot(value: string | undefined): number {
  if (value === undefined || value === '') return 0;
  if (!SLOT_PATTERN.test(value)) {
    throw new Error(`E2E_SLOT must be a non-negative integer, got "${value}"`);
  }
  return Number(value);
}

export const E2E_SLOT = parseSlot(process.env.E2E_SLOT);

function slotPort(slot0Port: number): number {
  return slot0Port + SLOT_PORT_STEP * E2E_SLOT;
}

function envPort(name: string, slot0Port: number): number {
  const value = process.env[name];
  return value ? Number(value) : slotPort(slot0Port);
}

export const LOCAL_HOST = 'localhost';
export const LOCAL_ORIGIN = `http://${LOCAL_HOST}`;

export const FUNCTIONAL_PORT = slotPort(3000);
export const VISUAL_PORT = slotPort(3001);
export const INTEGRATIONS_PORT = slotPort(3002);

export const FUNCTIONAL_BASE_URL =
  process.env.PLAYWRIGHT_BASE_URL || `${LOCAL_ORIGIN}:${FUNCTIONAL_PORT}`;
export const VISUAL_BASE_URL =
  process.env.PLAYWRIGHT_VISUAL_BASE_URL || `${LOCAL_ORIGIN}:${VISUAL_PORT}`;
export const INTEGRATIONS_BASE_URL =
  process.env.PLAYWRIGHT_INTEGRATIONS_BASE_URL ||
  `${LOCAL_ORIGIN}:${INTEGRATIONS_PORT}`;

// The mock server reads the same variables (e2e/mocks/constants.ts); Playwright
// passes the derived values to it when it starts the mocks
export const MOCK_HTTP_PORT = envPort('MOCK_HTTP_PORT', 4010);
export const MOCK_SMTP_PORT = envPort('MOCK_SMTP_PORT', 1025);
export const MOCK_PUBLIC_URL =
  process.env.MOCK_PUBLIC_URL ?? `${LOCAL_ORIGIN}:${MOCK_HTTP_PORT}`;

// The app and mocks are reached from the app server by this host (a service name in Docker)
export const MOCK_HOST = process.env.MOCK_HOST || LOCAL_HOST;
// Public address the tests call; the app reaches the same server at MOCK_SERVER_URL
export const MOCK_URL = process.env.MOCK_URL ?? MOCK_PUBLIC_URL;
export const MOCK_SERVER_URL = `http://${MOCK_HOST}:${MOCK_HTTP_PORT}`;
export const MOCK_SMTP_HOST = MOCK_HOST;

export const MOCK_HEALTH_URL = `${LOCAL_ORIGIN}:${MOCK_HTTP_PORT}/health`;
export const MOCK_ENDPOINT_PATHS = {
  turnstileVerify: '/turnstile/siteverify',
  google: '/google',
  otlp: '/otlp',
} as const;
