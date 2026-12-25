import { defineConfig, devices, type Project } from '@playwright/test';
import dotenv from 'dotenv';
import { fileURLToPath } from 'url';

import { appServerCommand, WEB_DIR } from './config/app-binary';
import {
  FUNCTIONAL_BASE_URL,
  FUNCTIONAL_PORT,
  INTEGRATIONS_BASE_URL,
  INTEGRATIONS_PORT,
  LOCAL_HOST,
  MOCK_ENDPOINT_PATHS,
  MOCK_HEALTH_URL,
  MOCK_HOST,
  MOCK_HTTP_PORT,
  MOCK_PUBLIC_URL,
  MOCK_SERVER_URL,
  MOCK_SMTP_PORT,
  VISUAL_BASE_URL,
  VISUAL_PORT,
} from './config/endpoints';
import {
  ADMIN_TEST_MATCH,
  CRON_TEST_MATCH,
  DESKTOP_ONLY_MATCH,
  INTEGRATIONS_TEST_MATCH,
  VISUAL_MOBILE_ONLY_MATCH,
  VISUAL_TEST_MATCH,
} from './config/patterns';
import { webkitUse } from './config/webkit';
import {
  getFunctionalDatabaseUrl,
  getVisualDatabaseUrl,
} from './utils/db/database-urls';
import { TIMEZONE_ID } from './utils/page/timezone';

// Load environment variables from .env file
dotenv.config({ path: fileURLToPath(new URL('../.env', import.meta.url)) });

const WEB_SERVER_TIMEOUT_MS = 120 * 1000,
  TEST_TIMEOUT_MS = 30 * 1000,
  EXPECT_TIMEOUT_MS = 5 * 1000;
const CI_RETRIES = 2,
  CI_WORKERS = 3;
const MAX_SCREENSHOT_DIFF_RATIO = 0.01;

const VISUAL_LOCALE = 'pl-PL';
const VISUAL_SNAPSHOT_PATH =
  '{testDir}/visual/__screenshots__/{testFileName}/{arg}-{projectName}-{platform}{ext}';
const SCREENSHOT_STYLE_PATH = './visual/screenshot.css';
// The PDF tests render pages, which have no viewport layout: desktop only
const PDF_TEST_MATCH = '**/visual/pdf-documents.spec.ts';

// DATABASE_URL names the server; the database names come from E2E_SLOT. The
// helpers in e2e/ read process.env.DATABASE_URL, and the workers load this
// file too, so pointing it at the slot's functional database here covers them all.
if (process.env.DATABASE_URL) {
  process.env.DATABASE_URL = getFunctionalDatabaseUrl(process.env.DATABASE_URL);
}
const functionalDatabaseUrl = process.env.DATABASE_URL ?? '';
const visualDatabaseUrl = functionalDatabaseUrl
  ? getVisualDatabaseUrl(functionalDatabaseUrl)
  : '';

const visualUse = {
  baseURL: VISUAL_BASE_URL,
  colorScheme: 'light' as const,
  locale: VISUAL_LOCALE,
  // Recharts skips its JS animations for reduced motion, so charts render fully drawn
  reducedMotion: 'reduce' as const,
  // Subpixel (LCD) text antialiasing depends on the host font config, so
  // grayscale antialiasing keeps snapshots identical across machines
  launchOptions: { args: ['--disable-lcd-text'] },
};

const REPO_ROOT = fileURLToPath(new URL('..', import.meta.url));

// Serves the Go binary and the SPA build on the port with the given database.
// All three servers run the same build, the way the Docker image runs once per database.
function appServer(
  port: number,
  databaseUrl: string,
  extraEnv: Record<string, string> = {},
  { prepareDatabases = false } = {}
) {
  const appUrl = `http://${LOCAL_HOST}:${port}`;
  return {
    cwd: REPO_ROOT,
    command: appServerCommand({ prepareDatabases }),
    url: appUrl,
    reuseExistingServer: !process.env.CI,
    timeout: WEB_SERVER_TIMEOUT_MS,
    env: {
      ...process.env,
      PORT: String(port),
      WEB_DIR,
      DATABASE_URL: databaseUrl,
      DATABASE_REPLICA_URLS: databaseUrl,
      AUTH_URL: appUrl,
      // Disable external services for E2E tests; the visual and integrations
      // servers turn the ones they need back on through extraEnv
      TURNSTILE_SITE_KEY: '',
      TURNSTILE_SECRET_KEY: '',
      GOOGLE_CLIENT_ID: '',
      GOOGLE_CLIENT_SECRET: '',
      SMTP_HOST: '',
      E2E_ALLOW_FIXED_NOW: 'true',
      // Fixed test key (base64 of "0123456789abcdef0123456789abcdef") so the
      // 2FA endpoints work against the spawned servers.
      TOTP_ENCRYPTION_KEY: 'MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=',
      ...extraEnv,
    },
  };
}

// Google sign-in and Turnstile are configured on the visual app so those
// elements appear in the snapshots; the Turnstile script itself is stubbed, so
// nothing there talks to Cloudflare or starts the OAuth flow
const visualEnv = {
  GOOGLE_CLIENT_ID: 'visual-google-client-id',
  GOOGLE_CLIENT_SECRET: 'visual-google-client-secret',
  TURNSTILE_SITE_KEY: 'visual-site-key',
  TURNSTILE_SECRET_KEY: 'visual-secret-key',
  TURNSTILE_VERIFY_URL: `${MOCK_SERVER_URL}${MOCK_ENDPOINT_PATHS.turnstileVerify}`,
};

// Turnstile, SMTP, Google sign-in and OpenTelemetry are on here, pointed at the local mocks
const integrationEnv = {
  APP_URL: INTEGRATIONS_BASE_URL,
  EMAIL_FROM: 'noreply@ekartoteka.test',
  SMTP_HOST: MOCK_HOST,
  SMTP_PORT: String(MOCK_SMTP_PORT),
  SMTP_SECURE: 'false',
  // The mock has no AUTH; without this the app would use the credentials in .env
  SMTP_USER: '',
  SMTP_PASS: '',
  TURNSTILE_SITE_KEY: 'mock-site-key',
  TURNSTILE_SECRET_KEY: 'mock-secret-key',
  TURNSTILE_VERIFY_URL: `${MOCK_SERVER_URL}${MOCK_ENDPOINT_PATHS.turnstileVerify}`,
  GOOGLE_CLIENT_ID: 'mock-google-client-id',
  GOOGLE_CLIENT_SECRET: 'mock-google-client-secret',
  GOOGLE_ISSUER_URL: `${MOCK_SERVER_URL}${MOCK_ENDPOINT_PATHS.google}`,
  // Traces, metrics and logs are exported to the mock, so every integration spec runs with OpenTelemetry on
  OTEL_EXPORTER_ENDPOINT: `${MOCK_SERVER_URL}${MOCK_ENDPOINT_PATHS.otlp}`,
  // Metrics are pushed every few seconds instead of every minute, so the metrics specs do not wait
  OTEL_METRIC_EXPORT_INTERVAL: '2000',
};

const mockServer = {
  cwd: REPO_ROOT,
  command: 'node_modules/.bin/tsx e2e/mocks/main.ts',
  url: MOCK_HEALTH_URL,
  reuseExistingServer: !process.env.CI,
  timeout: WEB_SERVER_TIMEOUT_MS,
  // The mocks read their ports from these variables (e2e/mocks/constants.ts)
  env: {
    ...process.env,
    MOCK_HTTP_PORT: String(MOCK_HTTP_PORT),
    MOCK_SMTP_PORT: String(MOCK_SMTP_PORT),
    MOCK_PUBLIC_URL,
  },
};

const functionalIgnore = [
  ADMIN_TEST_MATCH,
  VISUAL_TEST_MATCH,
  INTEGRATIONS_TEST_MATCH,
];

// Admin tests share seeded state, so each browser runs them one at a time
const adminProject = (name: string, use: Project['use']): Project => ({
  name,
  use,
  testMatch: ADMIN_TEST_MATCH,
  fullyParallel: false,
});

// Phone layouts: the functional tests, minus the cron and desktop-layout tests
const phoneProject = (name: string, use: Project['use']): Project => ({
  name,
  use,
  testIgnore: [...functionalIgnore, CRON_TEST_MATCH, DESKTOP_ONLY_MATCH],
});

/**
 * Playwright configuration for E2E tests.
 * @see https://playwright.dev/docs/test-configuration
 */
export default defineConfig({
  testDir: '.',
  globalSetup: './global-setup.ts',
  globalTeardown: './global-teardown.ts',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  // A test that only passes on a retry is a defect in the test or the app:
  // fail the run so the flake is fixed instead of hidden. Local runs have no
  // retries, so nothing can be marked flaky there; the rule is universal.
  failOnFlakyTests: true,
  retries: process.env.CI ? CI_RETRIES : 0,
  workers: process.env.CI ? CI_WORKERS : undefined,
  reporter: process.env.CI ? [['github'], ['list'], ['html']] : [['html']],
  use: {
    baseURL: FUNCTIONAL_BASE_URL,
    trace: 'retain-on-first-failure',
    screenshot: 'only-on-failure',
    // Dates come from UTC midnight timestamps; a fixed zone keeps assertions host independent
    timezoneId: TIMEZONE_ID,
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
      testIgnore: functionalIgnore,
    },
    phoneProject('chromium-mobile', devices['Pixel 7']),
    adminProject('chromium-admin', devices['Desktop Chrome']),
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
      testIgnore: functionalIgnore,
    },
    adminProject('firefox-admin', devices['Desktop Firefox']),
    {
      name: 'webkit',
      use: webkitUse(devices['Desktop Safari']),
      testIgnore: functionalIgnore,
    },
    adminProject('webkit-admin', webkitUse(devices['Desktop Safari'])),
    phoneProject('webkit-mobile', webkitUse(devices['iPhone 13'])),
    // Playwright has no Firefox phone profile: this is the phone viewport without touch
    phoneProject('firefox-mobile', {
      ...devices['Desktop Firefox'],
      viewport: devices['Pixel 7'].viewport,
      isMobile: true,
    }),
    {
      name: 'chromium-integrations',
      use: { ...devices['Desktop Chrome'], baseURL: INTEGRATIONS_BASE_URL },
      testMatch: INTEGRATIONS_TEST_MATCH,
      fullyParallel: false,
    },
    {
      name: 'visual-desktop',
      testMatch: VISUAL_TEST_MATCH,
      testIgnore: VISUAL_MOBILE_ONLY_MATCH,
      snapshotPathTemplate: VISUAL_SNAPSHOT_PATH,
      use: { ...devices['Desktop Chrome'], ...visualUse },
    },
    {
      name: 'visual-mobile',
      testMatch: VISUAL_TEST_MATCH,
      testIgnore: [PDF_TEST_MATCH],
      snapshotPathTemplate: VISUAL_SNAPSHOT_PATH,
      use: { ...devices['Pixel 7'], ...visualUse },
    },
  ],

  // The Go server runs three times (functional, visual, integrations) and the
  // mocks run once. Set PLAYWRIGHT_SKIP_WEBSERVER to target an app that is already up.
  // Playwright starts them one after another and before global setup, so the
  // first one creates and migrates the databases before it starts.
  webServer: process.env.PLAYWRIGHT_SKIP_WEBSERVER
    ? undefined
    : [
        appServer(
          FUNCTIONAL_PORT,
          functionalDatabaseUrl,
          {},
          { prepareDatabases: true }
        ),
        appServer(VISUAL_PORT, visualDatabaseUrl, visualEnv),
        mockServer,
        appServer(INTEGRATIONS_PORT, functionalDatabaseUrl, integrationEnv),
      ],

  timeout: TEST_TIMEOUT_MS,

  expect: {
    timeout: EXPECT_TIMEOUT_MS,
    toHaveScreenshot: {
      animations: 'disabled',
      maxDiffPixelRatio: MAX_SCREENSHOT_DIFF_RATIO,
      caret: 'hide',
      scale: 'css',
      stylePath: SCREENSHOT_STYLE_PATH,
    },
  },
});
