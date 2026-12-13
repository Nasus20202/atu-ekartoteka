/**
 * Databases used by E2E runs. Both live on the server named by DATABASE_URL:
 * functional specs use `e2e`, visual snapshots use `e2e_visual`. A non-zero
 * E2E_SLOT appends `_s<slot>` to both names, so parallel runs do not share data.
 */

import { E2E_SLOT } from '../config/endpoints';

const slotSuffix = E2E_SLOT === 0 ? '' : `_s${E2E_SLOT}`;

export const E2E_DATABASE_NAME = `e2e${slotSuffix}`;
export const VISUAL_DATABASE_NAME = `e2e_visual${slotSuffix}`;
export const MAINTENANCE_DATABASE_NAME = 'postgres';

export function withDatabaseName(
  connectionString: string,
  databaseName: string
): string {
  const url = new URL(connectionString);
  url.pathname = `/${databaseName}`;
  return url.toString();
}

export function getFunctionalDatabaseUrl(databaseUrl: string): string {
  return withDatabaseName(databaseUrl, E2E_DATABASE_NAME);
}

export function getVisualDatabaseUrl(databaseUrl: string): string {
  return withDatabaseName(databaseUrl, VISUAL_DATABASE_NAME);
}

/** The compose replica of the functional database (host port 5433). */
export function getReplicaDatabaseUrl(databaseUrl: string): string {
  const url = new URL(databaseUrl);
  url.port = '5433';
  url.pathname = `/${E2E_DATABASE_NAME}`;
  return url.toString();
}
