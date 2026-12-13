/**
 * The Go server and the SPA build the e2e suite runs against. Paths are
 * absolute (resolved from this file), so the suite runs from any directory.
 */

import { existsSync } from 'fs';
import { fileURLToPath } from 'url';

const repoPath = (relative: string) =>
  fileURLToPath(new URL(`../../${relative}`, import.meta.url));

export const APP_BINARY = repoPath('bin/ekartoteka');
/** Test-only helpers built from the server's Go packages (`make build`). */
export const E2E_TOOL = repoPath('bin/e2etool');
export const WEB_DIR = repoPath('web/dist');

const WEB_ENTRY = `${WEB_DIR}/index.html`;
const PREPARE_DATABASES = `${repoPath('node_modules/.bin/tsx')} ${repoPath('e2e/prepare-databases.ts')}`;
const BUILD_BINARY_HINT = 'bin/ekartoteka is missing: run `make build`';
const BUILD_WEB_HINT =
  'web/dist/index.html is missing: run `pnpm --filter web build`';

/** Global setup needs the binary (for migrations) even when the servers run elsewhere. */
export function assertAppBinaryBuilt(): void {
  if (!existsSync(APP_BINARY)) {
    throw new Error(`The e2e suite needs the Go server. ${BUILD_BINARY_HINT}`);
  }
}

/**
 * Shell command for a Playwright web server. The build check runs when the
 * server starts rather than when the config loads, so `playwright test --list`
 * works without a build, and a missing file stops the run with the fix.
 * The first server also prepares the databases (see prepare-databases.ts).
 */
export function appServerCommand({ prepareDatabases = false } = {}): string {
  return [
    `test -x ${APP_BINARY} || { echo '${BUILD_BINARY_HINT}' >&2; exit 1; }`,
    `test -f ${WEB_ENTRY} || { echo '${BUILD_WEB_HINT}' >&2; exit 1; }`,
    ...(prepareDatabases ? [`${PREPARE_DATABASES} || exit 1`] : []),
    `exec ${APP_BINARY} serve`,
  ].join('; ');
}
