import {
  createRootRoute,
  createRoute,
  createRouter,
  redirect,
} from '@tanstack/react-router';

import { GooglePage } from './google/google-page';
import { SignInForm } from './google/sign-in-form';
import { InboxPage } from './inbox/inbox-page';
import { Layout } from './layout';
import { OverviewPage } from './overview-page';
import { TelemetryPage } from './telemetry/telemetry-page';
import { TurnstilePage } from './turnstile/turnstile-page';

const rootRoute = createRootRoute();

// Opened by the app in place of Google, so it has no navigation
const signInRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/google/authorize',
  component: SignInForm,
});

const layoutRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'layout',
  component: Layout,
});

const overviewRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/',
  component: OverviewPage,
});

const inboxRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/inbox/{-$id}',
  component: InboxPage,
});

const googleRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/google',
  component: GooglePage,
});

const turnstileRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/turnstile',
  component: TurnstilePage,
});

const telemetryRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/telemetry',
  beforeLoad: () => {
    throw redirect({ to: '/telemetry/traces/{-$id}', replace: true });
  },
});

const tracesRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/telemetry/traces/{-$id}',
  component: () => <TelemetryPage key="traces" signal="traces" />,
});

// The ID is the trace to show the logs of
const logsRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/telemetry/logs/{-$id}',
  component: () => <TelemetryPage key="logs" signal="logs" />,
});

const metricsRoute = createRoute({
  getParentRoute: () => layoutRoute,
  path: '/telemetry/metrics/{-$id}',
  component: () => <TelemetryPage key="metrics" signal="metrics" />,
});

export const router = createRouter({
  routeTree: rootRoute.addChildren([
    signInRoute,
    layoutRoute.addChildren([
      overviewRoute,
      inboxRoute,
      googleRoute,
      turnstileRoute,
      telemetryRoute,
      tracesRoute,
      logsRoute,
      metricsRoute,
    ]),
  ]),
});

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}
