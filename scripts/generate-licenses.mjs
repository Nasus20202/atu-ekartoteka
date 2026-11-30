// Writes the list of installed packages and their licences that the licences
// page loads. The file is served from public/, so it is not bundled. Runs after
// every install (`postinstall`) and before every build (`prebuild`). The output
// is generated, not committed (see .gitignore).
import { execFileSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const outputPath = resolve(root, 'public/licenses/third-party-packages.json');

// `pnpm licenses list` covers every installed package, including dev tools.
// `--prod` would miss most of the app, because nearly all of it is in devDependencies.
const raw = execFileSync('pnpm', ['licenses', 'list', '--json'], {
  cwd: root,
  encoding: 'utf8',
  maxBuffer: 64 * 1024 * 1024,
  stdio: ['ignore', 'pipe', 'inherit'],
});
const groupedByLicense = JSON.parse(raw);

const packages = new Map();
for (const [license, items] of Object.entries(groupedByLicense)) {
  for (const item of items) {
    const versions = item.versions?.length ? item.versions : [''];
    for (const version of versions) {
      const key = `${item.name}@${version}`;
      if (packages.has(key)) continue;
      packages.set(key, {
        name: item.name,
        version,
        license: item.license || license || 'Unknown',
        author: typeof item.author === 'string' ? item.author : null,
        homepage: item.homepage ?? null,
      });
    }
  }
}

const entries = [...packages.values()].sort(
  (a, b) => a.name.localeCompare(b.name) || a.version.localeCompare(b.version)
);

mkdirSync(dirname(outputPath), { recursive: true });
writeFileSync(outputPath, `${JSON.stringify(entries, null, 2)}\n`);
console.log(`Wrote ${entries.length} packages to ${outputPath}`);
