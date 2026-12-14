import { tanstackRouter } from '@tanstack/router-plugin/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

import { ALIASES } from './aliases.ts';

const DEV_PORT = 3040;
const PREVIEW_PORT = 3041;

// In priority order: a module goes to the first group that matches it, and a
// group also takes the modules it imports, so libraries come before their users
const VENDOR_CHUNKS = [
  { name: 'react', test: /node_modules[\\/](react|react-dom|scheduler)[\\/]/ },
  { name: 'tanstack', test: /node_modules[\\/]@tanstack[\\/]/ },
  {
    name: 'vendor',
    test: /node_modules[\\/](decimal\.js|tailwind-merge|clsx)[\\/]/,
  },
  // PDF generation loads on demand; its libraries are split only to stay small
  {
    name: 'pdf-fonts',
    test: /node_modules[\\/](fontkit|brotli|fflate|unicode-[^\\/]+)[\\/]/,
  },
  { name: 'pdf-kit', test: /node_modules[\\/]pdfkit[\\/]/ },
  {
    name: 'pdf-render',
    test: /node_modules[\\/]@react-pdf[\\/]reconciler[\\/]/,
  },
  {
    name: 'pdf-layout',
    test: /node_modules[\\/](@react-pdf|yoga-layout|hyphen|bidi-js)[\\/]/,
  },
];

// The Go server in development.
const API_TARGET = process.env.WEB_API_TARGET ?? 'http://localhost:3000';

// The API under /api and the public auth mutations (register, password reset,
// email verification), whose paths predate the API prefix. Those paths are
// also SPA pages, so only their POST mutations are proxied; page loads stay
// with Vite, otherwise the dev server would load the built bundle from the
// Go server and the assets would 404.
const mutationOnly = {
  target: API_TARGET,
  changeOrigin: false,
  bypass: (req: { method?: string }) =>
    req.method === 'POST' ? undefined : '/index.html',
};
const proxy = {
  '/api': { target: API_TARGET, changeOrigin: false },
  '/register': mutationOnly,
  '/forgot-password': mutationOnly,
  '/reset-password': mutationOnly,
  '/verify-email': mutationOnly,
};

export default defineConfig({
  // Generates src/routeTree.gen.ts from the files of src/routes before the app and the tests load it
  plugins: [
    tanstackRouter({
      target: 'react',
      routesDirectory: './src/routes',
      generatedRouteTree: './src/routeTree.gen.ts',
    }),
    react(),
  ],
  resolve: { alias: ALIASES },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    emptyOutDir: true,
    rolldownOptions: {
      output: {
        // Libraries every page loads get their own chunks: each stays under the
        // size warning and stays cached across releases that change only the app
        codeSplitting: {
          groups: VENDOR_CHUNKS.map(({ name, test }, index) => ({
            name,
            test,
            priority: VENDOR_CHUNKS.length - index,
          })),
        },
      },
    },
  },
  server: {
    port: Number(process.env.WEB_PORT ?? DEV_PORT),
    strictPort: true,
    proxy,
  },
  preview: {
    port: Number(process.env.WEB_PORT ?? PREVIEW_PORT),
    strictPort: true,
    proxy,
  },
});
