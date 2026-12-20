import type { Page } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';
import { fileURLToPath } from 'url';

import { expect, test } from '../../fixtures';
import { FILE_INPUT_SELECTOR } from '../../utils/page/file-input';

const HOA_ID = 'TEST06';
const IMPORT_DIR = fileURLToPath(
  new URL(`../../test-data/import/${HOA_ID}`, import.meta.url)
);

interface ImportFile {
  name: string;
  content: string;
}

function readTestFile(name: string): string {
  return fs.readFileSync(path.join(IMPORT_DIR, name), 'latin1'); // nosemgrep: javascript.lang.security.audit.path-traversal.path-join-resolve-traversal.path-join-resolve-traversal -- repo-local test fixture path
}

function wplatyLines(): string[] {
  return readTestFile('wplaty.txt')
    .split('\n')
    .filter((line) => line.trim());
}

async function importFiles(adminPage: Page, files: ImportFile[]) {
  await adminPage.goto('/admin/import');
  await adminPage.locator(FILE_INPUT_SELECTOR).waitFor({ state: 'attached' });
  await adminPage.evaluate((selector) => {
    const input = document.querySelector(selector);
    input?.removeAttribute('webkitdirectory');
    input?.removeAttribute('directory');
  }, FILE_INPUT_SELECTOR);
  await adminPage.locator(FILE_INPUT_SELECTOR).setInputFiles(
    files.map(({ name, content }) => ({
      name: `${HOA_ID}/${name}`,
      mimeType: 'text/plain',
      buffer: Buffer.from(content, 'latin1'),
    }))
  );

  await Promise.all([
    adminPage.waitForResponse(
      (resp) =>
        resp.url().includes('/api/admin/import') && resp.status() === 200,
      { timeout: 30000 }
    ),
    adminPage.getByRole('button', { name: /^Importuj$/i }).click(),
  ]);
}

test.describe('Admin Import Multiple Files', () => {
  test.describe.configure({ mode: 'serial' });

  test('suffixed files of one kind are merged', async ({ adminPage }) => {
    const [first, ...rest] = wplatyLines();

    await importFiles(adminPage, [
      { name: 'lok.txt', content: readTestFile('lok.txt') },
      { name: 'nal_czynsztest.txt', content: readTestFile('nal_czynsz.txt') },
      { name: 'wplaty1.txt', content: `${first}\n` },
      { name: 'wplaty_2026.txt', content: `${rest.join('\n')}\n` },
    ]);

    await expect(
      adminPage.getByText(/Import zakończony pomyślnie/i)
    ).toBeVisible({ timeout: 15000 });
    await expect(adminPage.getByText(/Wspólnoty z błędami/i)).toHaveCount(0);
  });

  test('a record repeated in two files stops the import', async ({
    adminPage,
  }) => {
    const lines = wplatyLines();

    await importFiles(adminPage, [
      { name: 'lok.txt', content: readTestFile('lok.txt') },
      { name: 'wplaty1.txt', content: `${lines.join('\n')}\n` },
      { name: 'wplaty2.txt', content: `${lines[1]}\n` },
    ]);

    await expect(adminPage.getByText(/Wspólnoty z błędami/i)).toBeVisible({
      timeout: 15000,
    });
    await expect(
      adminPage
        .getByText(
          /Zduplikowane rekordy w plikach wplaty1\.txt i wplaty2\.txt \(1\)/
        )
        .first()
    ).toBeVisible();
  });
});
