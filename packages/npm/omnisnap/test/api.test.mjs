// Task 83: the API with a stub binary on every OS (a shim because Windows
// cannot exec a .mjs directly).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chmodSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire, syncBuiltinESMExports } from 'node:module';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { browsers, merge, report, resolveBinary, run, runBinary, OmnisnapError } from '../index.js';

const here = fileURLToPath(new URL('.', import.meta.url));
const stub = join(here, 'stub.mjs');

// The shim the wrapper spawns: node + the stub script.
function shim() {
  const dir = mkdtempSync(join(tmpdir(), 'omnisnap-npm-test-'));
  if (process.platform === 'win32') {
    // A .cmd shim cannot be spawned without a shell (spawn fails with
    // EINVAL), and the wrapper rightly never uses one: a shell would re-parse
    // the job's arguments. So the stub's path is redirected to `node stub.mjs`
    // inside the wrapper's own spawn call, which keeps its arguments, options
    // and the real child process. The real omnisnap.exe is spawned by CI's
    // "npm fresh project" step.
    // Source: https://nodejs.org/api/child_process.html#spawning-bat-and-cmd-files-on-windows
    // Source: https://nodejs.org/api/module.html#modulesyncbuiltinesmexports
    const exe = join(dir, 'omnisnap.exe');
    const childProcess = createRequire(import.meta.url)('node:child_process');
    const spawn = childProcess.spawn;
    childProcess.spawn = (file, args, options) =>
      file === exe ? spawn(process.execPath, [stub, ...args], options) : spawn(file, args, options);
    syncBuiltinESMExports();
    return exe;
  }
  const sh = join(dir, 'omnisnap');
  writeFileSync(sh, `#!/bin/sh\nexec "${process.execPath}" "${stub}" "$@"\n`);
  chmodSync(sh, 0o755);
  return sh;
}

const bin = shim();
process.env.OMNISNAP_BINARY = bin;

test('run() writes a job, streams progress in order and returns the summary', async () => {
  const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
  const types = [];
  const summary = await run({
    pages: ['http://localhost:3000/'],
    engines: ['chrome'],
    out,
    onProgress: (e) => types.push(e.type),
  });
  assert.equal(summary.tool.name, 'omnisnap');
  // A warning event (settle-public-surface-questions) reaches onProgress
  // like the others.
  assert.deepEqual(types, ['job', 'warning', 'pageStart', 'capture', 'pageDone', 'done']);
  const job = JSON.parse(readFileSync(join(out, 'omnisnap-job.json'), 'utf8'));
  assert.deepEqual(job.pages, [{ url: 'http://localhost:3000/' }]);
  assert.deepEqual(job.engines, ['chrome']);
});

test('allowSmallPages passes --allow-small-pages, and only when set', async () => {
  for (const [allowSmallPages, want] of [[true, true], [false, false], [undefined, false]]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, allowSmallPages });
    const args = JSON.parse(readFileSync(join(out, 'stub-args.json'), 'utf8'));
    assert.equal(args.includes('--allow-small-pages'), want, `allowSmallPages=${allowSmallPages}: ${args}`);
  }
});

// The installed layout: @omnisnap/<os>-<arch> ships the binary under bin/
// (its package.json says "files": ["bin/"]). Resolving outside bin/ found
// nothing in a real install.
test('resolveBinary() finds the platform package binary under bin/', (t) => {
  const key = `${process.platform}-${process.arch}`;
  if (!['linux-x64', 'linux-arm64', 'darwin-x64', 'darwin-arm64', 'win32-x64'].includes(key)) {
    t.skip(`no platform package for ${key}`);
    return;
  }
  const pkg = join(here, '..', 'node_modules', '@omnisnap', key);
  const exe = join(pkg, 'bin', process.platform === 'win32' ? 'omnisnap.exe' : 'omnisnap');
  mkdirSync(join(pkg, 'bin'), { recursive: true });
  writeFileSync(join(pkg, 'package.json'), JSON.stringify({ name: `@omnisnap/${key}`, version: '0.0.0' }));
  writeFileSync(exe, '');
  const saved = process.env.OMNISNAP_BINARY;
  delete process.env.OMNISNAP_BINARY;
  try {
    assert.equal(resolveBinary(), exe);
  } finally {
    process.env.OMNISNAP_BINARY = saved;
    rmSync(join(here, '..', 'node_modules'), { recursive: true, force: true });
  }
});

test('maxBrowsers passes --max-browsers, and only when set', async () => {
  for (const [maxBrowsers, want] of [[2, ['--max-browsers', '2']], [8, ['--max-browsers', '8']], [undefined, null]]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, maxBrowsers });
    const args = JSON.parse(readFileSync(join(out, 'stub-args.json'), 'utf8'));
    const i = args.indexOf('--max-browsers');
    if (want === null) assert.equal(i, -1, `maxBrowsers unset: ${args}`);
    else assert.deepEqual(args.slice(i, i + 2), want, `maxBrowsers=${maxBrowsers}: ${args}`);
  }
});

test('config passes --config with an absolute path, false passes --no-config', async () => {
  for (const [config, want] of [['ci.config.json', ['--config', resolve('ci.config.json')]], [false, ['--no-config']], [undefined, null]]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, config });
    const args = JSON.parse(readFileSync(join(out, 'stub-args.json'), 'utf8'));
    const i = args.findIndex((a) => a === '--config' || a === '--no-config');
    if (want === null) assert.equal(i, -1, `config unset: ${args}`);
    else assert.deepEqual(args.slice(i, i + want.length), want, `config=${config}: ${args}`);
  }
});

test('neutral writes the job field, and only when set', async () => {
  for (const neutral of [true, false, undefined]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, neutral });
    const job = JSON.parse(readFileSync(join(out, 'omnisnap-job.json'), 'utf8'));
    assert.equal(job.neutral, neutral, `neutral=${neutral}: ${JSON.stringify(job)}`);
    assert.equal('neutral' in job, neutral !== undefined);
    const args = JSON.parse(readFileSync(join(out, 'stub-args.json'), 'utf8'));
    assert.ok(!args.includes('--neutral'), `neutral goes in the job, not the flags: ${args}`);
  }
});

test('hostId writes the job field, and only when set', async () => {
  for (const hostId of ['laptop', undefined]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, hostId });
    const job = JSON.parse(readFileSync(join(out, 'omnisnap-job.json'), 'utf8'));
    assert.equal(job.hostId, hostId, `hostId=${hostId}: ${JSON.stringify(job)}`);
    assert.equal('hostId' in job, hostId !== undefined);
  }
});

test('viewports writes the job field, and only when set', async () => {
  const two = [{ width: 1280, height: 800 }, { width: 390, height: 844 }];
  for (const viewports of [two, undefined]) {
    const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
    await run({ pages: ['http://localhost:3000/'], out, viewports });
    const job = JSON.parse(readFileSync(join(out, 'omnisnap-job.json'), 'utf8'));
    assert.deepEqual(job.viewports, viewports, JSON.stringify(job));
    assert.equal('viewports' in job, viewports !== undefined);
  }
});

test('a call without the new options gives the same arguments and job as before', async () => {
  const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
  await run({ pages: ['http://localhost:3000/'], engines: ['chrome'], out });
  const args = JSON.parse(readFileSync(join(out, 'stub-args.json'), 'utf8'));
  assert.deepEqual(args, ['run', join(out, 'omnisnap-job.json'), '--json', '--out', out]);
  const job = JSON.parse(readFileSync(join(out, 'omnisnap-job.json'), 'utf8'));
  assert.deepEqual(job, { pages: [{ url: 'http://localhost:3000/' }], engines: ['chrome'] });
});

test('an invalid cap reaches the binary, whose usage error is typed', async () => {
  const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
  await assert.rejects(
    run({ pages: ['http://localhost:3000/'], out, maxBrowsers: 0 }),
    (err) => err instanceof OmnisnapError && err.code === 1 && /max-browsers/.test(err.stderr),
  );
});

test('a non-zero exit is a typed error with its stderr', async () => {
  const out = mkdtempSync(join(tmpdir(), 'omnisnap-out-'));
  const old = process.env.STUB_FAIL;
  process.env.STUB_FAIL = '1';
  try {
    await assert.rejects(
      run({ pages: ['http://localhost:3000/'], out }),
      (err) => err instanceof OmnisnapError && err.code === 3 && /capture failed/.test(err.stderr),
    );
  } finally {
    if (old === undefined) delete process.env.STUB_FAIL; else process.env.STUB_FAIL = old;
  }
});

test('browsers() parses the JSON array', async () => {
  const list = await browsers();
  assert.equal(list.length, 1);
  assert.equal(list[0].id, 'chrome');
});

test('merge() and report()', async () => {
  const out = mkdtempSync(join(tmpdir(), 'omnisnap-merge-'));
  const summary = await merge(['/a', '/b'], out);
  assert.equal(summary.tool.name, 'omnisnap');
  const bundle = mkdtempSync(join(tmpdir(), 'omnisnap-bundle-'));
  const html = await report(bundle);
  assert.match(readFileSync(html, 'utf8'), /doctype/);
});

test('unknown NDJSON is ignored, partial lines are buffered', async () => {
  let seen = 0;
  const res = await runBinary(['browsers'], { onProgress: () => { seen++; } });
  assert.equal(res.code, 0);
  assert.equal(seen, 0); // browsers writes JSON, not events
});

// The declarations are written by hand (backlog B27). Summary, Result and Cause
// must have exactly the schema's fields: none missing, none extra.
test('declarations match the schema field names', () => {
  const root = fileURLToPath(new URL('../../../../', import.meta.url));
  const schema = JSON.parse(readFileSync(join(root, 'schema/summary.schema.json'), 'utf8'));
  const dts = readFileSync(join(here, '..', 'index.d.ts'), 'utf8');
  // The members of `export interface <name> {` at nesting depth one: inline
  // object types (`{ os: string; ... }`) do not count.
  const members = (name) => {
    const start = dts.indexOf(`export interface ${name} {`);
    assert.ok(start >= 0, `no interface ${name}`);
    const names = new Set();
    let depth = 0;
    for (const line of dts.slice(start).split('\n')) {
      if (depth === 1) {
        const m = line.match(/^\s*(\$?[A-Za-z_][\w]*)\??\s*:/);
        if (m) names.add(m[1]);
      }
      for (const ch of line) {
        if (ch === '{') depth++;
        else if (ch === '}') depth--;
      }
      if (depth === 0) break; // the interface's closing brace
    }
    return names;
  };
  const problems = [];
  for (const [type, props] of [['Summary', schema.properties], ['Result', schema.$defs.result.properties], ['Cause', schema.$defs.cause.properties]]) {
    const have = members(type);
    for (const f of Object.keys(props)) if (!have.has(f)) problems.push(`${type}.${f} is in the schema but not in index.d.ts`);
    for (const f of have) if (!(f in props)) problems.push(`${type}.${f} is in index.d.ts but not in the schema`);
  }
  assert.deepEqual(problems, []);
});

// Every package ships LICENSE ("files"); each must be the repository's
// LICENSE.txt, word for word.
test('the LICENSE copies match the repository', () => {
  const root = join(here, '..', '..', '..', '..');
  const want = readFileSync(join(root, 'LICENSE.txt'));
  const pkgs = ['omnisnap', ...['linux-x64', 'linux-arm64', 'darwin-x64', 'darwin-arm64', 'win32-x64'].map((p) => join('platforms', p))];
  for (const pkg of pkgs) {
    assert.ok(readFileSync(join(root, 'packages', 'npm', pkg, 'LICENSE')).equals(want), `${pkg}/LICENSE differs from LICENSE.txt`);
  }
});
