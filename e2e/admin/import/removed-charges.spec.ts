import type { Page } from '@playwright/test';

import { expect, test } from '../../fixtures';
import { countHoaCharges } from '../../utils/hoa/count-hoa-charges';
import {
  type ImportFileEdit,
  selectImportFolder,
} from '../../utils/hoa/select-import-folder';

const HOA = 'TEST07';
const WRONG_CHARGE = 'Naliczenie omylkowe';
const CHARGES_FILE = 'nal_czynsz.txt';
const FEBRUARY_PERIOD = '#202602#';
const EXTRA_CHARGES = 51;
const PERCENT = 100;
const FIRST_EXTRA_LINE = 4;

const withoutLines =
  (marker: string): ImportFileEdit =>
  (name, text) =>
    name === CHARGES_FILE
      ? text
          .split('\n')
          .filter((line) => !line.includes(marker))
          .join('\n')
      : text;

const withExtraCharges: ImportFileEdit = (name, text) =>
  name === CHARGES_FILE
    ? [
        text.trimEnd(),
        ...Array.from(
          { length: EXTRA_CHARGES },
          (_, index) =>
            `W70001#TEST07-TEST07-00000-00001M#01/01/2026#31/01/2026#202601#${
              FIRST_EXTRA_LINE + index
            }#Dodatkowe ${index + 1}#1#szt#1#1,00`
        ),
      ].join('\n')
    : text;

async function importHoa(page: Page, edit?: ImportFileEdit) {
  await page.goto('/admin/import');
  await selectImportFolder(page, HOA, edit);
  await Promise.all([
    page.waitForResponse(
      (response) =>
        response.url().includes('/api/admin/import') &&
        response.status() === 200
    ),
    page.getByRole('button', { name: /^Importuj$/ }).click(),
  ]);
  await expect(
    page.getByRole('region', { name: 'Wynik importu' })
  ).toBeVisible();
}

// Both tests import the same association, so they must not overlap
test.describe.configure({ mode: 'serial' });

test.describe('Admin import removes charges that left the export', () => {
  test('a charge missing from the file is deleted and reported', async ({
    adminPage,
  }) => {
    await importHoa(adminPage);
    expect(await countHoaCharges(HOA)).toBe(4);

    await importHoa(adminPage, withoutLines(WRONG_CHARGE));

    expect(await countHoaCharges(HOA)).toBe(3);
    const result = adminPage.getByRole('region', { name: 'Wynik importu' });
    await expect(result.getByText('Usuniętych')).toBeVisible();
    await expect(result.getByText('Usunięte naliczenia (1)')).toBeVisible();
    await expect(
      result.getByText(
        new RegExp(`Lokal TEST07.*okres 202601, linia 3.*${WRONG_CHARGE}`)
      )
    ).toBeVisible();
  });

  test('a period that is absent from the file is left alone', async ({
    adminPage,
  }) => {
    await importHoa(adminPage);
    expect(await countHoaCharges(HOA)).toBe(4);

    await importHoa(adminPage, withoutLines(FEBRUARY_PERIOD));

    expect(await countHoaCharges(HOA)).toBe(4);
    const result = adminPage.getByRole('region', { name: 'Wynik importu' });
    await expect(result.getByText('Usunięte naliczenia')).toHaveCount(0);
    await expect(result.getByText('Usuniętych')).toHaveCount(0);
  });

  test('a large removal waits for confirmation and changes nothing until then', async ({
    adminPage,
  }) => {
    await importHoa(adminPage, withExtraCharges);
    const withExtras = 4 + EXTRA_CHARGES;
    expect(await countHoaCharges(HOA)).toBe(withExtras);

    await importHoa(adminPage);

    const result = adminPage.getByRole('region', { name: 'Wynik importu' });
    await expect(
      result.getByText('Import wstrzymany: wspólnota nie została zmieniona')
    ).toBeVisible();
    await expect(
      result.getByText(
        `${EXTRA_CHARGES} z ${withExtras} naliczeń (${Math.round((EXTRA_CHARGES / withExtras) * PERCENT)}%)`
      )
    ).toBeVisible();
    await expect(adminPage.getByText('Wspólnoty z błędami')).toHaveCount(0);
    await expect(adminPage.getByText('Błędy plików')).toHaveCount(0);
    expect(await countHoaCharges(HOA)).toBe(withExtras);

    await Promise.all([
      adminPage.waitForResponse(
        (response) =>
          response.url().includes('/api/admin/import') &&
          response.status() === 200
      ),
      result
        .getByRole('button', {
          name: `Zaimportuj ponownie z usunięciem ${EXTRA_CHARGES} naliczeń`,
        })
        .click(),
    ]);

    await expect(
      result.getByText(`Usunięte naliczenia (${EXTRA_CHARGES})`)
    ).toBeVisible();
    await expect(result.getByText('Import wstrzymany')).toHaveCount(0);
    expect(await countHoaCharges(HOA)).toBe(4);
  });
});
