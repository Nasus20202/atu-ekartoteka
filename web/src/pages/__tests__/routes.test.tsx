import { existsSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { describe, expect, it } from 'vitest';

import { APP_PAGES } from '@/pages/routes';
import { pagePatterns } from '@/platform/router/segment';
import { ROUTES } from '@/platform/title/routes';

const sorted = (values: string[]) => [...values].sort();

/** `/admin/apartments/:hoaId` -> `admin/apartments/[hoaId]`, the folder of the page. */
const folderOf = (pattern: string) =>
  pattern
    .split('/')
    .filter(Boolean)
    .map((part) => (part.startsWith(':') ? `[${part.slice(1)}]` : part))
    .join('/');

const APP_DIR = join(dirname(fileURLToPath(import.meta.url)), '..');
const GROUPS = ['', '(auth)'];
const pageExists = (folder: string) =>
  GROUPS.some((group) => existsSync(join(APP_DIR, group, folder, 'page.tsx')));

describe('route tree', () => {
  it('has exactly the pages of routes.json', () => {
    expect(sorted(pagePatterns(APP_PAGES))).toEqual(
      sorted(ROUTES.map((route) => route.pattern))
    );
  });

  it('keeps every page in the folder of its address, as src/app did', () => {
    const missing = ROUTES.map((route) => route.pattern).filter(
      (pattern) => !pageExists(folderOf(pattern))
    );

    expect(missing).toEqual([]);
  });
});
