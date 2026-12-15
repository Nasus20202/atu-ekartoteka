// Writes the literal types of the route table, so the SPA cannot name a page or
// a guard that routes.json does not have. Run through `pnpm generate:routes`.
import { execFileSync } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const source = resolve(here, '../../internal/platform/webshell/routes.json');
const target = resolve(here, '../src/platform/title/route-types.gen.ts');

const routes = JSON.parse(readFileSync(source, 'utf8'));
const patterns = routes.map((route) => route.pattern);
const guards = [
  ...new Set(routes.map((route) => route.guard ?? 'public')),
].sort();

const literals = (values) => values.map((value) => `'${value}'`).join(', ');

const output = `// Generated from internal/platform/webshell/routes.json by scripts/generate-route-types.mjs. Do not edit.

const ROUTE_GUARDS = [${literals(guards)}] as const;

const ROUTE_PATTERNS = [${literals(patterns)}] as const;

export type RouteGuardName = (typeof ROUTE_GUARDS)[number];
export type RoutePattern = (typeof ROUTE_PATTERNS)[number];
`;

writeFileSync(target, output);
execFileSync('pnpm', ['exec', 'prettier', '--write', target], {
  cwd: resolve(here, '..'),
  stdio: 'inherit',
});
