export const APP_NAME = 'ATU Ekartoteka';
export const COPYRIGHT_HOLDER = 'Krzysztof Nasuta';
export const APP_LICENSE = 'GNU Affero General Public License v3.0 (AGPL-3.0)';
export const SOURCE_URL = 'https://github.com/nasus20202/atu-ekartoteka';
/** The first release in CHANGELOG.md (0.2.0) is dated 2025-11-20. */
export const FIRST_COPYRIGHT_YEAR = 2025;

/** "2026" in the first year, "2026–2027" afterwards. */
export function copyrightYears(now: Date = new Date()): string {
  const year = now.getFullYear();
  return year > FIRST_COPYRIGHT_YEAR
    ? `${FIRST_COPYRIGHT_YEAR}–${year}`
    : `${FIRST_COPYRIGHT_YEAR}`;
}

export function copyrightLine(now?: Date): string {
  return `© ${copyrightYears(now)} ${COPYRIGHT_HOLDER}`;
}
