/**
 * Fictional settlements of one year that add up, for seeding the database.
 * `bin/e2etool settlement-samples` builds them with the server's parsers.
 */

import { execFileSync } from 'child_process';

import { E2E_TOOL } from '../../config/app-binary';

interface Samples {
  utility: {
    header: object;
    summaries: object[];
    lines: object[];
    readings: object[];
  };
  annual: { header: object; items: object[] };
}

const cache = new Map<number, Samples>();

function samples(year: number): Samples {
  let found = cache.get(year);
  if (!found) {
    const output = execFileSync(E2E_TOOL, ['settlement-samples', String(year)]);
    found = JSON.parse(output.toString()) as Samples;
    cache.set(year, found);
  }
  return found;
}

export const utilitySample = (year: number) => samples(year).utility;
export const annualSample = (year: number) => samples(year).annual;
