import type { Options } from 'k6/options';

// Limits are twice the worst value measured in CI at the peak load in
// config.ts, over recent runs including one on a stalled runner (which slowed
// every endpoint at once), rounded up, and never under 20ms (avg) or 100ms
// (p95). They catch regressions, not jitter: a missing index or an N+1 query
// costs hundreds of ms under this load, while a slow shared runner stays
// within them. Recalibrate from the performance-results artifacts when the
// seed, the load or the scenarios change. A few endpoints are set by judgement
// instead (see 'admin hoa apartments').
const SCENARIO_LIMITS: Record<string, { avg: number; p95: number }> = {
  public: { avg: 20, p95: 100 },
  login: { avg: 170, p95: 220 },
  user_journey: { avg: 30, p95: 100 },
  admin_journey: { avg: 60, p95: 250 },
  import_preview: { avg: 30, p95: 100 },
};

// Slowest endpoints, tracked on their own so one regression is not hidden
// by the scenario average
const ENDPOINT_P95_LIMITS: Record<string, number> = {
  'dashboard context': 100,
  'dashboard user': 100,
  'dashboard charge totals': 100,
  'dashboard monthly charges': 100,
  'dashboard votings': 100,
  'votings awaiting': 100,
  'charges overview': 100,
  'apartment charges': 100,
  'payments overview': 100,
  'payment details': 100,
  'settlements default apartment': 100,
  'tenant settlements': 250,
  '/api/account/me': 100,
  '/api/admin/stats': 1000,
  '/api/admin/hoa': 100,
  '/api/admin/apartments': 175,
  'admin hoa apartments': 200,
  'admin apartment page': 100,
  'admin apartment search': 350,
  '/api/admin/users': 100,
  '/api/admin/unassigned-apartments': 100,
  '/api/admin/settings': 100,
  'auth login': 220,
  'settlement import preview': 100,
};

export const THRESHOLDS: Options['thresholds'] = {
  http_req_failed: ['rate<0.001'],
  checks: ['rate>0.999'],
  // Arrival-rate scenarios must keep their schedule
  dropped_iterations: ['count==0'],
  http_req_duration: ['p(99)<400'],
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
