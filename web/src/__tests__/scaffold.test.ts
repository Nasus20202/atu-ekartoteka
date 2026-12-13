import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { describe, expect, it } from 'vitest';

const read = (relative: string) =>
  readFileSync(fileURLToPath(new URL(relative, import.meta.url)), 'utf8');

const shell = read('../../index.html');
const fonts = read('../fonts/fonts.css');

describe('index.html', () => {
  it('holds the head region the server replaces', () => {
    expect(shell).toMatch(
      /<!--app-head:start-->\s*<title>ATU Ekartoteka<\/title>\s*<!--app-head:end-->/
    );
  });

  it('is a Polish document with the root, the tracking script and the font variables', () => {
    expect(shell).toContain('<html lang="pl">');
    expect(shell).toContain('<div id="root"></div>');
    expect(shell).toContain('<script src="/api/tracking" defer></script>');
    expect(shell).toContain(
      '<body class="font-geist-sans-variable font-geist-mono-variable antialiased">'
    );
  });

  it('applies the stored or system theme before the first paint', () => {
    expect(shell).toContain("localStorage.getItem('theme')");
    expect(shell).toContain("c.remove('light','dark')");
    expect(shell).toContain('(prefers-color-scheme: dark)');
  });
});

describe('fonts.css', () => {
  it('keeps the size-adjusted fallbacks next/font generated', () => {
    expect(fonts).toContain('ascent-override: 95.94%');
    expect(fonts).toContain('size-adjust: 104.76%');
    expect(fonts).toContain('size-adjust: 134.59%');
    expect(fonts).toContain("--font-geist-sans: 'Geist', 'Geist Fallback'");
    expect(fonts).toContain(
      "--font-geist-mono: 'Geist Mono', 'Geist Mono Fallback'"
    );
  });
});
