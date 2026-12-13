import type { Options } from 'k6/options';

// Limits are regression guards, not targets: several times the p95 measured
// locally against the Go server on a reduced seed (400 apartments), because
// CI runs the production-sized dataset (10k apartments) on shared runners
// whose CPU varies a lot. The scenarios hit the JSON endpoints the SPA
// calls, so a regression such as an endpoint loading every row still fails
// the run. Page documents are the static shell and are covered by the
// public scenario only.
const SCENARIO_LIMITS: Record<string, { avg: number; p95: number }> = {
  public: { avg: 25, p95: 75 },
  login: { avg: 150, p95: 375 },
  user_journey: { avg: 100, p95: 250 },
  admin_journey: { avg: 100, p95: 250 },
  // Six-file previews: the pure-Go reader parses a printout in about
  // 0.5ms locally; the limit guards a 10x regression either way.
  import_preview: { avg: 500, p95: 1000 },
};

// Slowest endpoints, tracked on their own so one regression is not hidden
// by the scenario average
const ENDPOINT_P95_LIMITS: Record<string, number> = {
  'dashboard context': 200,
  'dashboard user': 200,
  'dashboard charge totals': 200,
  'dashboard monthly charges': 200,
  'dashboard votings': 200,
  'votings awaiting': 200,
  'charges overview': 250,
  'apartment charges': 250,
  'payments overview': 250,
  'payment details': 250,
  'settlements default apartment': 200,
  'tenant settlements': 300,
  '/api/account/me': 200,
  '/api/admin/stats': 300,
  '/api/admin/hoa': 200,
  '/api/admin/apartments': 250,
  'admin hoa apartments': 250,
  'admin apartment page': 300,
  'admin apartment search': 250,
  '/api/admin/users': 250,
  '/api/admin/unassigned-apartments': 250,
  '/api/admin/settings': 200,
  'auth login': 375,
  'settlement import preview': 1000,
};

export const THRESHOLDS: Options['thresholds'] = {
  http_req_failed: ['rate<0.001'],
  checks: ['rate>0.999'],
  // Arrival-rate scenarios must keep their schedule
  dropped_iterations: ['count==0'],
  http_req_duration: ['p(99)<750'],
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
