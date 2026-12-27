import { spawn } from 'node:child_process';
import { createRequire } from 'node:module';
import { mkdtemp, chmod, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const require = createRequire(new URL('../web/package.json', import.meta.url));
const { chromium } = require('playwright');
const binary = process.env.LOCALOPS_BENCH_BINARY ? resolve(process.env.LOCALOPS_BENCH_BINARY) : resolve(import.meta.dirname, '../bin/localops');
const sampleScript = resolve(import.meta.dirname, 'benchmark_idle.py');
const address = '127.0.0.1:18887';
const password = 'localops disposable connected benchmark';
const clients = Number(process.argv[2] || '1');
if (!Number.isInteger(clients) || clients < 0 || clients > 4) throw new Error('client count must be 0..4');
const seconds = Number(process.argv[3] || '15');
if (!Number.isInteger(seconds) || seconds < 5 || seconds > 300) throw new Error('sample duration must be 5..300 seconds');
const state = await mkdtemp(join(tmpdir(), 'localops-connected-'));
await chmod(state, 0o700);
let server;
let browser;

function waitClose(child) { return new Promise((done) => child.once('close', done)); }

try {
  const init = spawn(binary, ['init', '-state-dir', state, '-listen', address], { stdio: ['pipe', 'ignore', 'pipe'] });
  let initError = '';
  init.stderr.on('data', (chunk) => { initError += chunk.toString(); });
  init.stdin.end(password + '\n');
  if (await waitClose(init) !== 0) throw new Error(`Initialization failed: ${initError}`);
  server = spawn(binary, ['-state-dir', state, '-listen', address], { stdio: 'ignore' });
  let ready = false;
  for (let attempt = 0; attempt < 100; attempt++) {
    if (server.exitCode !== null) break;
    try { const response = await fetch(`http://${address}/api/v1/health`); if (response.ok) { ready = true; break; } } catch { /* Starting. */ }
    await new Promise((done) => setTimeout(done, 100));
  }
  if (!ready) throw new Error('Disposable server did not become ready');
  if (clients > 0) {
    browser = await chromium.launch({ executablePath: process.env.LOCALOPS_E2E_CHROMIUM || '/usr/bin/chromium', chromiumSandbox: true, headless: true });
    const page = await browser.newPage();
    await page.goto(`http://${address}/`);
    await page.getByLabel('Passphrase').fill(password);
    const stream = page.waitForResponse((response) => response.url().endsWith('/api/v1/system/events'));
    await page.getByRole('button', { name: 'Sign in' }).click();
    await stream;
    await page.getByText('Live data', { exact: false }).waitFor();
    const sessionState = await page.context().storageState();
    for (let index = 1; index < clients; index++) {
      const context = await browser.newContext({ storageState: sessionState });
      const clientPage = await context.newPage();
      const connected = clientPage.waitForResponse((response) => response.url().endsWith('/api/v1/system/events'));
      await clientPage.goto(`http://${address}/`);
      await connected;
      await clientPage.getByText('Live data', { exact: false }).waitFor();
    }
  }
  const sample = spawn('python3', [sampleScript, String(server.pid), '--seconds', String(seconds)], { stdio: ['ignore', 'pipe', 'pipe'] });
  let output = '', error = '';
  sample.stdout.on('data', (chunk) => { output += chunk.toString(); });
  sample.stderr.on('data', (chunk) => { error += chunk.toString(); });
  if (await waitClose(sample) !== 0) throw new Error(`Sampling failed: ${error}`);
  process.stdout.write(`connected_browsers=${clients}\n${output}`);
} finally {
  if (browser) await browser.close();
  if (server) { server.kill('SIGTERM'); if (server.exitCode === null) await waitClose(server); }
  await rm(state, { recursive: true, force: true });
}
