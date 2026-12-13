import { fixupPluginRules } from '@eslint/compat';
import { defineConfig, globalIgnores } from 'eslint/config';
import prettierConfig from 'eslint-config-prettier';
import importPlugin from 'eslint-plugin-import';
import jsxA11y from 'eslint-plugin-jsx-a11y';
import prettierPlugin from 'eslint-plugin-prettier';
import react from 'eslint-plugin-react';
import reactHooks from 'eslint-plugin-react-hooks';
import simpleImportSort from 'eslint-plugin-simple-import-sort';
import unusedImports from 'eslint-plugin-unused-imports';
import globals from 'globals';
import tseslint from 'typescript-eslint';

// Relative imports hide the module's place in the tree; the @ alias does not.
const RELATIVE_IMPORTS = {
  group: ['../*', './*'],
  message:
    'Relative imports are not allowed. Use @ alias instead (e.g., @/components/...).',
};

// The SPA has no server: these belong to the removed Next.js application.
const SERVER_FRAMEWORK_IMPORTS = {
  group: ['next', 'next/*', 'next-auth', 'next-auth/*', 'next-themes'],
  message:
    'Use @/platform/router, @/platform/session and @/platform/theme instead of the Next.js packages.',
};

const TEST_FILES = ['**/__tests__/**', '**/*.test.ts', '**/*.test.tsx'];

const eslintConfig = defineConfig([
  {
    files: ['**/*.{js,jsx,mjs,ts,tsx,mts}'],
    plugins: {
      react: fixupPluginRules(react),
      'react-hooks': reactHooks,
      'jsx-a11y': jsxA11y,
    },
    languageOptions: {
      globals: { ...globals.browser, ...globals.node },
      // See the root eslint.config.mjs: pin the project root so eslint also
      // works when invoked from the repository root (lint-staged).
      parserOptions: { tsconfigRootDir: import.meta.dirname },
    },
    settings: { react: { version: 'detect' } },
    rules: {
      ...react.configs.recommended.rules,
      ...reactHooks.configs.recommended.rules,
      'react/no-unknown-property': 'off',
      'react/react-in-jsx-scope': 'off',
      'react/prop-types': 'off',
      'react/jsx-no-target-blank': 'off',
      'jsx-a11y/alt-text': ['warn', { elements: ['img'] }],
      'jsx-a11y/aria-props': 'warn',
      'jsx-a11y/aria-proptypes': 'warn',
      'jsx-a11y/aria-unsupported-elements': 'warn',
      'jsx-a11y/role-has-required-aria-props': 'warn',
      'jsx-a11y/role-supports-aria-props': 'warn',
    },
  },
  ...tseslint.configs.recommended,
  {
    rules: {
      '@typescript-eslint/no-unused-vars': [
        'warn',
        { varsIgnorePattern: '^_', argsIgnorePattern: '^_' },
      ],
      '@typescript-eslint/no-unused-expressions': 'warn',
    },
  },
  prettierConfig,
  {
    plugins: {
      prettier: prettierPlugin,
      import: fixupPluginRules(importPlugin),
      'simple-import-sort': simpleImportSort,
      'unused-imports': unusedImports,
    },
    rules: {
      'prettier/prettier': 'error',

      // Import sorting
      'simple-import-sort/imports': 'error',
      'simple-import-sort/exports': 'error',

      // Remove unused imports
      'unused-imports/no-unused-imports': 'error',
      'unused-imports/no-unused-vars': [
        'error',
        {
          vars: 'all',
          varsIgnorePattern: '^_',
          args: 'after-used',
          argsIgnorePattern: '^_',
        },
      ],

      // Prevent duplicate imports and merge them
      'import/no-duplicates': ['error', { 'prefer-inline': true }],

      // Keep modules small; blank lines and comments are not counted
      'max-lines': [
        'error',
        { max: 200, skipBlankLines: true, skipComments: true },
      ],

      // Forbid relative imports - enforce @ alias
      'no-restricted-imports': [
        'error',
        { patterns: [RELATIVE_IMPORTS, SERVER_FRAMEWORK_IMPORTS] },
      ],
    },
  },
  // Fields prefixed with `legacy` hold values loaded from the input files that
  // are known to be incorrect; only tests may touch them
  {
    files: ['src/**/*.ts', 'src/**/*.tsx'],
    ignores: TEST_FILES,
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: 'Identifier[name=/^legacy/]',
          message:
            'Identifiers starting with "legacy" hold incorrect imported values. Use the figures derived from Charge records instead.',
        },
      ],
    },
  },
  // Tests may use `any` and grow beyond the module size limit
  {
    files: TEST_FILES,
    rules: {
      '@typescript-eslint/no-explicit-any': 'off',
      'max-lines': 'off',
    },
  },
  // Tool configs sit beside each other, outside the @ alias
  {
    files: ['*.config.ts', '*.config.mjs', 'aliases.ts'],
    rules: { 'no-restricted-imports': 'off' },
  },
  globalIgnores([
    'dist/**',
    'coverage/**',
    'node_modules/**',
    'src/api/gen/**',
    'src/platform/api/schema.d.ts',
  ]),
]);

export default eslintConfig;
