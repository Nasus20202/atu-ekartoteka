import type { Options } from 'k6/options';

// Limits follow CI measurements at the peak load in config.ts: each is twice
// the value measured there times the run-to-run spread of that metric (worst
// / median over 30 CI runs, at least 1.25), rounded up, and never under 10ms
// (avg) or 15ms (p95) so sub-millisecond endpoints do not fail on runner
// jitter. A 2-3x slowdown of an endpoint fails the run; normal variance does
// not. Recalibrate from the performance-results artifacts when the seed, the
// load or the scenarios change.
const SCENARIO_LIMITS: Record<string, { avg: number; p95: number }> = {
  public: { avg: 10, p95: 15 },
  login: { avg: 150, p95: 170 },
  user_journey: { avg: 10, p95: 20 },
  admin_journey: { avg: 45, p95: 170 },
  import_preview: { avg: 25, p95: 60 },
};

// Slowest endpoints, tracked on their own so one regression is not hidden
// by the scenario average
const ENDPOINT_P95_LIMITS: Record<string, number> = {
  'dashboard context': 15,
  'dashboard user': 25,
  'dashboard charge totals': 15,
  'dashboard monthly charges': 20,
  'dashboard votings': 15,
  'votings awaiting': 15,
  'charges overview': 25,
  'apartment charges': 25,
  'payments overview': 25,
  'payment details': 20,
  'settlements default apartment': 15,
  'tenant settlements': 30,
  '/api/account/me': 15,
  '/api/admin/stats': 500,
  '/api/admin/hoa': 30,
  '/api/admin/apartments': 100,
  'admin hoa apartments': 20,
  'admin apartment page': 40,
  'admin apartment search': 250,
  '/api/admin/users': 25,
  '/api/admin/unassigned-apartments': 90,
  '/api/admin/settings': 15,
  'auth login': 170,
  'settlement import preview': 60,
};

export const THRESHOLDS: Options['thresholds'] = {
  http_req_failed: ['rate<0.001'],
  checks: ['rate>0.999'],
  // Arrival-rate scenarios must keep their schedule
  dropped_iterations: ['count==0'],
  http_req_duration: ['p(99)<150'],
  ...Object.fromEntries(
    Object.entries(SCENARIO_LIMITS).map(([scenario, { avg, p95 }]) => [
      `http_req_duration{scenario:${scenario}}`,
      [`avg<${avg}`, `p(95)<${p95}`],
    ])
  ),
  ...Object.fromEntries(
    Object.entries(ENDPOINT_P95_LIMITS).map(([name, p95]) => [
      `http_req_duration{name:${name}}`,
      [`p(95)<${p95}`],
    ])
  ),
};
