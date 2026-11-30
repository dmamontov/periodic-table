import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { type FullConfig } from '@playwright/test';

const composeFile = fileURLToPath(new URL('../../../../deploy/local/docker-compose.yml', import.meta.url));
const fixtures = fileURLToPath(new URL('../../../backend/tests/fixtures/', import.meta.url));

export default function globalSetup(config: FullConfig): () => void {
  const projectConfig = config.projects[0];
  if (!projectConfig?.use.baseURL) {
    throw new Error('The browser test project needs a base URL');
  }
  const { outputDir } = projectConfig;
  const port = new URL(projectConfig.use.baseURL).port;
  const project = `periodic-browser-${randomUUID()}`;
  const env = { ...process.env, WEB_PORT: port };

  function compose(args: string[], input?: string): string {
    return execFileSync('docker', ['compose', '-f', composeFile, '--project-name', project, ...args], {
      env,
      input,
      encoding: 'utf8',
      stdio: ['pipe', 'pipe', 'pipe'],
      timeout: 600_000,
    }).trim();
  }

  function cleanup(): void {
    try {
      mkdirSync(outputDir, { recursive: true });
      writeFileSync(join(outputDir, 'compose.log'), compose(['logs', '--no-color', '--tail', '100']));
    } finally {
      compose(['down', '--volumes', '--rmi', 'local']);
    }
  }

  try {
    process.stdout.write(`Starting disposable Compose project ${project} on port ${port}\n`);
    compose(['up', '-d', '--build', '--wait']);
    compose(
      [
        'run',
        '-T',
        '--rm',
        '--no-deps',
        '-v',
        `${join(fixtures, 'spectrum.xml')}:/fixture/spectrum.xml:ro`,
        'catalog-init',
        'collection',
        'U',
        '--accessible',
      ],
      readFileSync(join(fixtures, 'collection-answers.txt'), 'utf8'),
    );
    process.env.E2E_SPECTRUM_ID = compose([
      'exec',
      '-T',
      'postgres',
      'psql',
      '-U',
      'catalog_owner',
      '-d',
      'catalog',
      '-Atqc',
      `SELECT spectrum_id FROM collection_samples JOIN active_catalog USING (version_id)
       WHERE symbol = 'U' AND role = 'current'`,
    ]);
    if (!process.env.E2E_SPECTRUM_ID) {
      throw new Error('The synthetic collection has no spectrum');
    }
  } catch (error) {
    try {
      cleanup();
    } catch (cleanupError) {
      throw new AggregateError([error, cleanupError], 'The browser stack failed to start and clean up');
    }
    throw error;
  }

  return cleanup;
}
