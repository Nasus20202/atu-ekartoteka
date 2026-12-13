import { describe, expect, it } from 'vitest';

import { APP_NAME, formatDocumentTitle } from '@/lib/shared/document-title';

const PAGE_TITLE_TEMPLATE = formatDocumentTitle('%s');

describe('document title', () => {
  it('appends the app name to a page title', () => {
    expect(formatDocumentTitle('Logowanie')).toBe(`Logowanie | ${APP_NAME}`);
  });

  it('fills the metadata template with the page title', () => {
    expect(PAGE_TITLE_TEMPLATE.replace('%s', 'Profil')).toBe(
      `Profil | ${APP_NAME}`
    );
  });
});
