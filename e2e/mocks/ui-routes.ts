import tailwindcss from '@tailwindcss/postcss';
import {
  type BuildContext,
  type BuildOptions,
  context,
  type Plugin,
} from 'esbuild';
import { readFile } from 'fs/promises';
import type { ServerResponse } from 'http';
import postcss from 'postcss';
import { fileURLToPath } from 'url';

import { HTTP_OK } from './http';

const PAGE_PATHS = ['/', '/google', '/turnstile'];
// The rest of these addresses names the selected item
const PAGE_WITH_ITEM_PATTERN = /^\/(inbox|telemetry)(\/|$)/;
const PAGE_FILE = new URL('./ui/index.html', import.meta.url);
const ENTRY_FILE = fileURLToPath(new URL('./ui/main.tsx', import.meta.url));

const ASSET_TYPES = new Map([
  ['/ui/app.js', 'text/javascript; charset=utf-8'],
  ['/ui/app.css', 'text/css; charset=utf-8'],
]);

const tailwindPlugin: Plugin = {
  name: 'tailwind',
  setup(build) {
    const processor = postcss([tailwindcss()]);
    build.onLoad({ filter: /\/ui\/styles\.css$/ }, async ({ path }) => {
      const source = await readFile(path, 'utf8');
      const { css } = await processor.process(source, { from: path });
      return { contents: css, loader: 'css' };
    });
  },
};

const BUILD_OPTIONS = {
  entryPoints: { app: ENTRY_FILE },
  outdir: 'ui',
  bundle: true,
  minify: true,
  write: false,
  jsx: 'automatic',
  loader: { '.woff2': 'dataurl' },
  plugins: [tailwindPlugin],
  define: { 'process.env.NODE_ENV': '"production"' },
} satisfies BuildOptions;

let bundler: Promise<BuildContext<typeof BUILD_OPTIONS>> | undefined;

/** Bundles in memory on request, so a page reload shows an edit without a build step. */
async function bundleAsset(pathname: string): Promise<Uint8Array> {
  bundler ??= context(BUILD_OPTIONS);
  const { outputFiles } = await (await bundler).rebuild();
  const file = outputFiles.find(({ path }) => path.endsWith(pathname));
  if (!file) throw new Error(`${pathname} is not in the bundle`);
  return file.contents;
}

export async function closeBundler(): Promise<void> {
  await (await bundler)?.dispose();
}

/** Every page is the same React app, which renders by the address. */
export async function sendPage(res: ServerResponse): Promise<void> {
  const page = await readFile(PAGE_FILE);
  res.writeHead(HTTP_OK, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end(page);
}

/** Returns false when the path is neither a page nor one of its assets. */
export async function handleUi(
  res: ServerResponse,
  pathname: string
): Promise<boolean> {
  if (PAGE_PATHS.includes(pathname) || PAGE_WITH_ITEM_PATTERN.test(pathname)) {
    await sendPage(res);
    return true;
  }
  const contentType = ASSET_TYPES.get(pathname);
  if (!contentType) return false;
  const asset = await bundleAsset(pathname);
  res.writeHead(HTTP_OK, { 'Content-Type': contentType }).end(asset);
  return true;
}
