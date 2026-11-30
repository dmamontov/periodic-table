import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vitest/config';
import vue from '@vitejs/plugin-vue';

function referenceFixture() {
  const moduleId = 'virtual:catalog-reference';
  const resolvedId = '\0' + moduleId;
  let fixture: string | undefined;

  return {
    name: 'catalog-reference-fixture',
    resolveId(id: string) {
      return id === moduleId ? resolvedId : undefined;
    },
    load(id: string) {
      if (id !== resolvedId) return;
      fixture ??= execFileSync('go', ['run', './apps/backend/cmd/periodic', 'catalog', 'reference'], {
        cwd: fileURLToPath(new URL('../../', import.meta.url)),
        encoding: 'utf8',
        maxBuffer: 2 * 1024 * 1024,
      });
      return 'export default ' + fixture;
    },
  };
}

export default defineConfig({
  define: {
    __APP_VERSION__: JSON.stringify('test'),
  },
  plugins: [vue(), referenceFixture()],
  test: {
    environment: 'jsdom',
    environmentOptions: {
      jsdom: {
        url: 'http://localhost/',
      },
    },
    include: ['tests/**/*.test.ts'],
    setupFiles: ['./tests/setup.ts'],
    coverage: {
      provider: 'v8',
      include: [
        'src/catalog/**/*.ts',
        'src/utils/**/*.ts',
        'src/composables/**/*.ts',
        'src/locales/**/*.ts',
        'src/theme/**/*.ts',
        'src/components/common/**/*.vue',
        'src/components/layout/**/*.vue',
        'src/components/table/**/*.vue',
        'src/components/element/**/*.vue',
        'src/components/collection/**/*.vue',
      ],
      thresholds: {
        lines: 100,
        statements: 100,
        functions: 100,
        branches: 100,
      },
    },
  },
});
