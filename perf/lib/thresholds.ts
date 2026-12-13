import type { Options } from 'k6/options';

// Limits follow CI measurements at the peak load in config.ts: each is twice
// the value measured there times the run-to-run spread of that metric (worst
// / median over 30 CI runs, at least 1.25) and at least twice the worst value
// of any run at this load, rounded up, and never under 10ms
// (avg) or 50ms (p95). At this load runner stalls of several hundred ms
// reach the p95 of the fastest endpoints in some runs (one run measured 5ms
// and the next 16ms), so a p95 under 50ms is noise; a 2-5ms endpoint still
// fails at a 10x slowdown, and a slower one at 2-3x. Recalibrate from the performance-results artifacts when the seed, the
// load or the scenarios change.
const SCENARIO_LIMITS: Record<string, { avg: number; p95: number }> = {
  public: { avg: 10, p95: 50 },
  login: { avg: 150, p95: 190 },
  user_journey: { avg: 20, p95: 50 },
  admin_journey: { avg: 60, p95: 225 },
  import_preview: { avg: 30, p95: 60 },
};

// Slowest endpoints, tracked on their own so one regression is not hidden
// by the scenario average
const ENDPOINT_P95_LIMITS: Record<string, number> = {
  'dashboard context': 50,
  'dashboard user': 50,
  'dashboard charge totals': 50,
  'dashboard monthly charges': 50,
  'dashboard votings': 50,
  'votings awaiting': 50,
  'charges overview': 50,
  'apartment charges': 50,
  'payments overview': 50,
  'payment details': 50,
  'settlements default apartment': 50,
  'tenant settlements': 60,
  '/api/account/me': 50,
  '/api/admin/stats': 650,
  '/api/admin/hoa': 50,
  '/api/admin/apartments': 150,
  'admin hoa apartments': 50,
  'admin apartment page': 70,
  'admin apartment search': 325,
  '/api/admin/users': 50,
  '/api/admin/unassigned-apartments': 150,
  '/api/admin/settings': 50,
  'auth login': 190,
  'settlement import preview': 60,
};

export const THRESHOLDS: Options['thresholds'] = {
  http_req_failed: ['rate<0.001'],
  checks: ['rate>0.999'],
  // Arrival-rate scenarios must keep their schedule
  dropped_iterations: ['count==0'],
  http_req_duration: ['p(99)<180'],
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
