import { check } from 'k6';
import http from 'k6/http';

import { ensureLoggedIn } from '../lib/auth.ts';
import { ADMIN, BASE_URL } from '../lib/config.ts';

// Settlement import preview is read-only, so it can be exercised under load
// without mutating the seeded data. One iteration previews six copies of a
// real settlement printout, the shape of a small HOA batch. Uploads travel
// as base64(gzip(file)) (the API decodes nothing else) and k6 cannot gzip,
// so the fixture is the pre-compressed corpus printout, regenerated with:
//   gzip -9 -c -n internal/settlements/testdata/corpus/edge/utility-annotated-letter.pdf | base64 -w0 > perf/fixtures/settlement-upload.b64
const fixture = open('../fixtures/settlement-upload.b64').trim();
const PREVIEW_FILES = 6;
const payload = JSON.stringify({
  files: Array.from({ length: PREVIEW_FILES }, (_, i) => ({
    name: `utility-${i}.pdf`,
    content: fixture,
  })),
  cleanImport: false,
  skipValidation: false,
});

export function importPreviewScenario() {
  ensureLoggedIn(ADMIN);
  const res = http.post(
    `${BASE_URL}/api/admin/import/settlements/preview`,
    payload,
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'settlement import preview' },
    }
  );
  check(res, {
    'settlement import preview 200': (r) => r.status === 200,
    'settlement import preview answers files': (r) =>
      String(r.body).includes('"files"'),
  });
}
