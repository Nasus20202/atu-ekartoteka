import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

import { ALIASES } from './aliases.ts';

export default defineConfig({
  plugins: [react()],
  test: {
    globals: true,
    environment: 'jsdom',
    // VM pool keeps per-file isolation but avoids re-booting a process per
    // file: ~2.5x faster than the default `forks` pool on this suite.
    pool: 'vmForks',
    setupFiles: ['./src/__tests__/setup.ts'],
    exclude: ['**/node_modules/**', '**/dist/**'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json', 'json-summary', 'html', 'lcov'],
      reportsDirectory: './coverage',
      include: ['src/**/*.{ts,tsx}'],
      exclude: [
        '**/*.d.ts',
        // Generated API types
        'src/api/gen/**',
        // Generated route tree
        'src/routeTree.gen.ts',
        'src/platform/title/route-types.gen.ts',
        // Type-only modules without runtime code
        'src/lib/shared/types/*.ts',
        '**/types.ts',
        // Test setup and shared fixtures
        'src/__tests__/**',
        // Route shells and the entry point, covered by E2E tests
        'src/app/**/{page,layout,not-found,error,loading}.tsx',
        'src/main.tsx',
      ],
      thresholds: {
        lines: 95,
        branches: 95,
        functions: 95,
        statements: 95,
      },
    },
  },
  resolve: { alias: ALIASES },
});
