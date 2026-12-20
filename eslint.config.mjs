// Lints the code at the repository root: the E2E harness, the mock services,
// the k6 scripts and the configs. web/ has its own config, which ESLint uses
// for the files below it.
import { fixupPluginRules } from '@eslint/compat';
import { defineConfig, globalIgnores } from 'eslint/config';
import prettierConfig from 'eslint-config-prettier';
import importPlugin from 'eslint-plugin-import';
import playwright from 'eslint-plugin-playwright';
import prettierPlugin from 'eslint-plugin-prettier';
import reactHooks from 'eslint-plugin-react-hooks';
import simpleImportSort from 'eslint-plugin-simple-import-sort';
import unusedImports from 'eslint-plugin-unused-imports';
import globals from 'globals';
import tseslint from 'typescript-eslint';

// E2E code loads its SQL from e2e/test-data/seed/*.sql with loadSql() instead
// of writing it inline.
const INLINE_SQL = {
  selector:
    "CallExpression[callee.property.name='query'][arguments.0.type=/^(Literal|TemplateLiteral)$/]",
  message:
    'Do not write SQL inline in e2e code. Put it in e2e/test-data/seed/*.sql and load it with loadSql().',
};

const eslintConfig = defineConfig([
  {
    files: ['**/*.{js,mjs,ts,tsx,mts}'],
    languageOptions: {
      globals: { ...globals.node },
      // Two tsconfigs exist (root and web/); pin this config to the root
      // one so lint-staged can run eslint from the repository root.
      parserOptions: { tsconfigRootDir: import.meta.dirname },
    },
  },
  ...tseslint.configs.recommended,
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
      'simple-import-sort/imports': 'error',
      'simple-import-sort/exports': 'error',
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
      '@typescript-eslint/no-unused-vars': 'off',
      'import/no-duplicates': ['error', { 'prefer-inline': true }],
    },
  },
  {
    files: ['e2e/**/*.ts'],
    ...playwright.configs['flat/recommended'],
    rules: {
      ...playwright.configs['flat/recommended'].rules,
      'playwright/expect-expect': [
        'error',
        {
          // Helpers that assert on the page and are called from a test
          assertFunctionNames: [
            'expect',
            'expectColumnBottomLock',
            'expectNoHorizontalOverflow',
            'openFirstApartment',
          ],
        },
      ],
      'playwright/no-conditional-in-test': 'error',
      'playwright/no-focused-test': 'error',
      'playwright/no-skipped-test': 'warn',
      'playwright/valid-expect': 'error',
      'playwright/no-wait-for-timeout': 'warn',
      'playwright/no-force-option': 'warn',
      'no-restricted-syntax': ['error', INLINE_SQL],
    },
  },
  {
    files: ['e2e/mocks/ui/**/*.{ts,tsx}'],
    ...reactHooks.configs.flat.recommended,
  },
  globalIgnores([
    'web/**',
    'bin/**',
    // Go code
    'internal/**',
    'node_modules/**',
    '**/playwright-report/**',
    '**/test-results/**',
    'coverage/**',
    'perf-results/**',
    '.opencode/**',
    '.agents/**',
    '.claude/**',
  ]),
]);

export default eslintConfig;
