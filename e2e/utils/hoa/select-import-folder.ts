import type { Page } from '@playwright/test';
import * as fs from 'fs';

import { FILE_INPUT_SELECTOR } from '../page/file-input';

const IMPORT_DIR = new URL('../../test-data/import/', import.meta.url);
const HOA_FOLDER = /^TEST\d+$/;

/** Changes the text of one file before it is selected, to play a later export. */
export type ImportFileEdit = (fileName: string, text: string) => string;

/**
 * Select the sample files of one HOA folder in the import page, as if the
 * admin had picked the folder. `edit` can change the text of a file first.
 */
export async function selectImportFolder(
  page: Page,
  hoaId: string,
  edit: ImportFileEdit = (_, text) => text
) {
  if (!HOA_FOLDER.test(hoaId))
    throw new Error(`Unknown import folder ${hoaId}`);
  const folder = new URL(`${hoaId}/`, IMPORT_DIR);
  const files = fs
    .readdirSync(folder)
    .filter((name) => name.endsWith('.txt'))
    .map((name) => ({
      name: `${hoaId}/${name}`,
      mimeType: 'text/plain',
      buffer: Buffer.from(
        edit(name, fs.readFileSync(new URL(name, folder), 'latin1')),
        'latin1'
      ),
    }));

  await page.locator(FILE_INPUT_SELECTOR).waitFor({ state: 'attached' });
  // webkitdirectory stops Playwright from setting individual files
  await page.evaluate((selector) => {
    const input = document.querySelector(selector);
    input?.removeAttribute('webkitdirectory');
    input?.removeAttribute('directory');
  }, FILE_INPUT_SELECTOR);
  await page.locator(FILE_INPUT_SELECTOR).setInputFiles(files);
}
