import { fileURLToPath } from 'node:url';

const path = (relative: string) =>
  fileURLToPath(new URL(relative, import.meta.url));

/** Shared by the Vite build and Vitest; the order matters, `@routes` is not under `@/`. */
export const ALIASES = [
  {
    find: '@routes',
    replacement: path('../internal/platform/webshell/routes.json'),
  },
  // The callback rule has one golden file for the Go and the browser copy
  {
    find: '@weburl-golden',
    replacement: path('../internal/shared/weburl/testdata/golden.json'),
  },
  { find: /^@\//, replacement: `${path('./src')}/` },
];
