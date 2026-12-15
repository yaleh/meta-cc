'use strict';

/**
 * node:test coverage for plugin-src/scripts/launch-mcp.js — the first-run
 * download + sha256 verify + cache launcher that makes a marketplace install
 * (which copies a git tree with no built binary) able to start the MCP server.
 *
 * The tests drive the launcher as a subprocess against a local HTTP server, so
 * every arm (download, cache reuse, checksum mismatch, 404, network failure,
 * unsupported platform) is exercised through the real exit-code path. Nothing
 * here touches github.com or the network.
 *
 * Run: node --test tests/scripts/launch-mcp.test.js
 */

const { test } = require('node:test');
const assert = require('node:assert/strict');
const http = require('node:http');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const { spawn } = require('node:child_process');

const REPO_ROOT = path.resolve(__dirname, '..', '..');
const LAUNCHER = path.join(REPO_ROOT, 'plugin-src', 'scripts', 'launch-mcp.js');
const {
  resolvePlatform,
  PLATFORM_MAP,
  assetName,
  tagFor,
  parseChecksums,
  readPluginVersion,
} = require(LAUNCHER);

const VERSION = '3.9.0';
const TAG = 'v3.9.0';
const LINUX = { platform: 'linux-amd64', ext: '' };

let seq = 0;
const tmpDirs = [];
function makeTmp(prefix) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `meta-cc-launcher-${prefix}-${seq++}-`));
  tmpDirs.push(dir);
  return dir;
}

process.on('exit', () => {
  for (const dir of tmpDirs) {
    try {
      fs.rmSync(dir, { recursive: true, force: true });
    } catch {
      /* best effort */
    }
  }
});

function sha256(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

/** A fake "MCP binary": a shell script that records that it was executed. */
function fakeBinarySource() {
  return '#!/bin/sh\nprintf "executed\\n" > "$META_CC_TEST_MARKER"\nexit 0\n';
}

/** A fake binary that records WHICH copy ran (`label`), to tell sources apart. */
function markerBinary(label) {
  return `#!/bin/sh\nprintf "${label}\\n" > "$META_CC_TEST_MARKER"\nexit 0\n`;
}

/**
 * Write the version-independent stable install the sync script's --install-only
 * produces: <root>/meta-cc-mcp + .version/.sha256 sidecars.
 */
function writeStableInstall(root, { body = markerBinary('stable'), version = '4.0.0', digest } = {}) {
  fs.mkdirSync(root, { recursive: true });
  const binary = path.join(root, 'meta-cc-mcp');
  fs.writeFileSync(binary, body, { mode: 0o755 });
  fs.writeFileSync(`${binary}.version`, `${version}\n`);
  fs.writeFileSync(`${binary}.sha256`, `${digest || sha256(Buffer.from(body))}\n`);
  return binary;
}

function makePluginRoot(version = VERSION) {
  const root = makeTmp('plugin-root');
  fs.mkdirSync(path.join(root, '.claude-plugin'), { recursive: true });
  fs.writeFileSync(
    path.join(root, '.claude-plugin', 'plugin.json'),
    `${JSON.stringify({ name: 'meta-cc', version }, null, 2)}\n`,
  );
  return root;
}

function baseEnv(overrides = {}) {
  const env = { ...process.env };
  for (const key of [
    'CLAUDE_PLUGIN_ROOT',
    'CLAUDE_PLUGIN_DATA',
    'META_CC_MCP_BINARY',
    'META_CC_MCP_LAUNCHER_DRY_RUN',
    'META_CC_MCP_RELEASE_BASE',
    'META_CC_MCP_FORCE_OS',
    'META_CC_MCP_FORCE_ARCH',
    'META_CC_MCP_LOCK_TIMEOUT_MS',
    'META_CC_STABLE_ROOT',
    'META_CC_SYNC_RELEASE_ROOT',
  ]) {
    delete env[key];
  }
  // Hermetic default: an empty stable root, so a developer host's real
  // ~/.local/share/meta-cc install can never change what these tests measure.
  return { ...env, META_CC_STABLE_ROOT: makeTmp('stable-root'), ...overrides };
}

function runLauncher(args, env) {
  // Asynchronous on purpose: the release server lives in THIS process, so a
  // blocking spawnSync call here would deadlock (the launcher's HTTP request
  // could never be answered while the event loop is parked).
  return new Promise((resolve, reject) => {
    const child = spawn(process.execPath, [LAUNCHER, ...args], { env });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk) => {
      stdout += chunk;
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk;
    });
    const timer = setTimeout(() => {
      child.kill('SIGKILL');
      reject(new Error(`launcher did not exit within 60s; stderr so far: ${stderr}`));
    }, 60000);
    child.on('error', (err) => {
      clearTimeout(timer);
      reject(err);
    });
    child.on('close', (status, signal) => {
      clearTimeout(timer);
      resolve({ status, signal, stdout, stderr });
    });
  });
}

/**
 * Local release server: serves /<tag>/checksums.txt and /<tag>/<asset>.
 * `assets` maps file name -> Buffer; `delayMs` slows the asset response so
 * concurrent-launcher tests can observe the download lock.
 */
async function startReleaseServer({ assets, checksums, delayMs = 0 }) {
  const requests = [];
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent((req.url || '').split('?')[0]);
    requests.push(urlPath);
    const name = urlPath.split('/').pop();
    const body = name === 'checksums.txt' ? checksums : assets.get(name);
    const send = () => {
      if (body === undefined) {
        res.statusCode = 404;
        res.end('not found');
        return;
      }
      res.statusCode = 200;
      res.end(body);
    };
    if (delayMs) setTimeout(send, delayMs);
    else send();
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address();
  return {
    base: `http://127.0.0.1:${port}`,
    requests,
    assetRequests: () => requests.filter((p) => !p.endsWith('/checksums.txt')),
    close: () => new Promise((resolve) => server.close(resolve)),
  };
}

function checksumLine(buf, name) {
  return `${sha256(buf)}  ${name}\n`;
}

test('platform map covers the five published release assets', () => {
  assert.deepEqual(Object.keys(PLATFORM_MAP).sort(), [
    'darwin/arm64',
    'darwin/x64',
    'linux/arm64',
    'linux/x64',
    'win32/x64',
  ]);
  assert.deepEqual(resolvePlatform('linux', 'x64'), { platform: 'linux-amd64', ext: '' });
  assert.deepEqual(resolvePlatform('linux', 'arm64'), { platform: 'linux-arm64', ext: '' });
  assert.deepEqual(resolvePlatform('darwin', 'x64'), { platform: 'darwin-amd64', ext: '' });
  assert.deepEqual(resolvePlatform('darwin', 'arm64'), { platform: 'darwin-arm64', ext: '' });
  assert.deepEqual(resolvePlatform('win32', 'x64'), { platform: 'windows-amd64', ext: '.exe' });
  assert.equal(resolvePlatform('freebsd', 'x64'), null);
  assert.equal(resolvePlatform('linux', 'ia32'), null);
});

test('asset names match the release workflow naming', () => {
  assert.equal(tagFor(VERSION), TAG);
  assert.equal(assetName(VERSION, LINUX), 'meta-cc-mcp-v3.9.0-linux-amd64');
  assert.equal(
    assetName(VERSION, { platform: 'windows-amd64', ext: '.exe' }),
    'meta-cc-mcp-v3.9.0-windows-amd64.exe',
  );
  // A plugin.json that already carries the tag prefix must not double it.
  assert.equal(assetName('v3.9.0', LINUX), 'meta-cc-mcp-v3.9.0-linux-amd64');
});

test('checksums.txt parsing accepts sha256sum and binary-mode lines', () => {
  const map = parseChecksums(
    [
      'bc9d1cedd82cacbca98f49545bca7349704b060e62e7a288e64e31c006db5c9b  meta-cc-mcp-v3.9.0-linux-amd64',
      'df3ef5f213a9bafcc38b7cad0ef9685bcd4f8f41e4c6a450feb862eda3871917 *meta-cc-mcp-v3.9.0-windows-amd64.exe',
      'not a checksum line',
      '',
    ].join('\n'),
  );
  assert.equal(map.size, 2);
  assert.equal(map.get('meta-cc-mcp-v3.9.0-linux-amd64'), 'bc9d1cedd82cacbca98f49545bca7349704b060e62e7a288e64e31c006db5c9b');
  assert.equal(map.get('meta-cc-mcp-v3.9.0-windows-amd64.exe'), 'df3ef5f213a9bafcc38b7cad0ef9685bcd4f8f41e4c6a450feb862eda3871917');
});

test('plugin version is read from the agy manifest when Claude files are absent', () => {
  // An agy plugin install carries .antigravity-plugin/plugin.json; a staged
  // plugin may omit the Claude manifest entirely.
  const root = makeTmp('agy-plugin-root');
  fs.mkdirSync(path.join(root, '.antigravity-plugin'), { recursive: true });
  fs.writeFileSync(
    path.join(root, '.antigravity-plugin', 'plugin.json'),
    JSON.stringify({ name: 'meta-cc', version: '4.2.1' }),
  );
  assert.equal(readPluginVersion(root), '4.2.1');
});

test('plugin version falls back through the documented manifest layouts', () => {
  // Claude stays first; a bare root plugin.json is the last resort.
  const root = makeTmp('version-fallback-root');
  fs.writeFileSync(path.join(root, 'plugin.json'), JSON.stringify({ version: '1.2.3' }));
  assert.equal(readPluginVersion(root), '1.2.3');

  const empty = makeTmp('version-missing-root');
  assert.throws(() => readPluginVersion(empty), /no manifest carries a non-empty "version"/);
});

test('dry run resolves platform and cache path without any network call', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const server = await startReleaseServer({ assets: new Map(), checksums: '' });
  try {
    const result = await runLauncher(['--dry-run'], baseEnv({
      CLAUDE_PLUGIN_ROOT: pluginRoot,
      CLAUDE_PLUGIN_DATA: pluginData,
      META_CC_MCP_RELEASE_BASE: server.base,
      META_CC_MCP_FORCE_OS: 'linux',
      META_CC_MCP_FORCE_ARCH: 'x64',
    }));
    assert.equal(result.status, 0, result.stderr);
    const info = JSON.parse(result.stdout.trim());
    assert.equal(info.platform, 'linux-amd64');
    assert.equal(info.version, VERSION);
    assert.equal(info.cacheDir, path.join(pluginData, 'mcp-bin', TAG, 'linux-amd64'));
    assert.equal(info.source, 'download');
    assert.equal(server.requests.length, 0, 'dry run must not hit the network');
  } finally {
    await server.close();
  }
});

test('first start downloads, verifies sha256, caches, and executes the asset', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const marker = path.join(makeTmp('marker'), 'executed');
  const binary = Buffer.from(fakeBinarySource());
  const name = assetName(VERSION, LINUX);
  const server = await startReleaseServer({
    assets: new Map([[name, binary]]),
    checksums: checksumLine(binary, name),
  });
  try {
    const env = baseEnv({
      CLAUDE_PLUGIN_ROOT: pluginRoot,
      CLAUDE_PLUGIN_DATA: pluginData,
      META_CC_MCP_RELEASE_BASE: server.base,
      META_CC_MCP_FORCE_OS: 'linux',
      META_CC_MCP_FORCE_ARCH: 'x64',
      META_CC_TEST_MARKER: marker,
    });
    const first = await runLauncher([], env);
    assert.equal(first.status, 0, first.stderr);
    assert.ok(fs.existsSync(marker), 'verified binary should have been executed');

    const cached = path.join(pluginData, 'mcp-bin', TAG, 'linux-amd64', 'meta-cc-mcp');
    assert.ok(fs.existsSync(cached), `expected cached binary at ${cached}`);
    assert.equal(fs.readFileSync(`${cached}.sha256`, 'utf8').trim(), sha256(binary));
    assert.equal(server.assetRequests().length, 1);
    assert.match(first.stderr, /downloaded and verified/);
  } finally {
    await server.close();
  }
});

test('warm cache runs offline and a simulated plugin update reuses the binary', async () => {
  const pluginData = makeTmp('plugin-data');
  const markerDir = makeTmp('marker');
  const marker = path.join(markerDir, 'executed');
  const binary = Buffer.from(fakeBinarySource());
  const name = assetName(VERSION, LINUX);
  const server = await startReleaseServer({
    assets: new Map([[name, binary]]),
    checksums: checksumLine(binary, name),
  });
  const base = {
    CLAUDE_PLUGIN_DATA: pluginData,
    META_CC_MCP_RELEASE_BASE: server.base,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  };

  // Cold start into plugin root A.
  const rootA = makePluginRoot();
  const cold = await runLauncher([], baseEnv({ ...base, CLAUDE_PLUGIN_ROOT: rootA }));
  assert.equal(cold.status, 0, cold.stderr);
  assert.equal(server.assetRequests().length, 1);

  // Network gone: a warm cache alone must still start the server.
  await server.close();
  fs.rmSync(marker, { force: true });
  const warm = await runLauncher([], baseEnv({ ...base, CLAUDE_PLUGIN_ROOT: rootA }));
  assert.equal(warm.status, 0, warm.stderr);
  assert.ok(fs.existsSync(marker), 'cached binary should have been executed');
  assert.match(warm.stderr, /using cached binary/);

  // Simulated plugin update: a brand-new plugin root (new installPath), same
  // version, same CLAUDE_PLUGIN_DATA — the cached binary is reused, not
  // re-downloaded.
  const rootB = makePluginRoot();
  fs.rmSync(marker, { force: true });
  const afterUpdate = await runLauncher([], baseEnv({ ...base, CLAUDE_PLUGIN_ROOT: rootB }));
  assert.equal(afterUpdate.status, 0, afterUpdate.stderr);
  assert.ok(fs.existsSync(marker));
  assert.match(afterUpdate.stderr, /using cached binary/);
});

test('checksum mismatch exits non-zero and executes nothing', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const marker = path.join(makeTmp('marker'), 'executed');
  const name = assetName(VERSION, LINUX);
  const served = Buffer.from(fakeBinarySource());
  const tampered = Buffer.from(`${fakeBinarySource()}# tampered\n`);
  const server = await startReleaseServer({
    assets: new Map([[name, served]]),
    checksums: checksumLine(tampered, name),
  });
  try {
    const result = await runLauncher([], baseEnv({
      CLAUDE_PLUGIN_ROOT: pluginRoot,
      CLAUDE_PLUGIN_DATA: pluginData,
      META_CC_MCP_RELEASE_BASE: server.base,
      META_CC_MCP_FORCE_OS: 'linux',
      META_CC_MCP_FORCE_ARCH: 'x64',
      META_CC_TEST_MARKER: marker,
    }));
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /checksum mismatch/);
    assert.equal(fs.existsSync(marker), false, 'a mismatched binary must never execute');
    assert.equal(
      fs.existsSync(path.join(pluginData, 'mcp-bin', TAG, 'linux-amd64', 'meta-cc-mcp')),
      false,
      'a mismatched download must not be cached',
    );
  } finally {
    await server.close();
  }
});

test('HTTP 404 exits non-zero with an actionable line and executes nothing', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const marker = path.join(makeTmp('marker'), 'executed');
  const name = assetName(VERSION, LINUX);
  const server = await startReleaseServer({ assets: new Map(), checksums: checksumLine(Buffer.from('x'), name) });
  try {
    const result = await runLauncher([], baseEnv({
      CLAUDE_PLUGIN_ROOT: pluginRoot,
      CLAUDE_PLUGIN_DATA: pluginData,
      META_CC_MCP_RELEASE_BASE: server.base,
      META_CC_MCP_FORCE_OS: 'linux',
      META_CC_MCP_FORCE_ARCH: 'x64',
      META_CC_TEST_MARKER: marker,
    }));
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /HTTP 404/);
    assert.equal(fs.existsSync(marker), false);
  } finally {
    await server.close();
  }
});

test('network failure exits non-zero and executes nothing', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const marker = path.join(makeTmp('marker'), 'executed');
  // Bind then immediately release a port so the connection is refused.
  const probe = http.createServer();
  await new Promise((resolve) => probe.listen(0, '127.0.0.1', resolve));
  const deadBase = `http://127.0.0.1:${probe.address().port}`;
  await new Promise((resolve) => probe.close(resolve));

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: pluginData,
    META_CC_MCP_RELEASE_BASE: deadBase,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /network error|timeout/);
  assert.equal(fs.existsSync(marker), false);
});

test('unsupported platform exits non-zero with the supported list', async () => {
  const pluginRoot = makePluginRoot();
  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_MCP_FORCE_OS: 'freebsd',
    META_CC_MCP_FORCE_ARCH: 'x64',
  }));
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /unsupported platform freebsd\/x64/);
  assert.match(result.stderr, /META_CC_MCP_BINARY/);
});

test('META_CC_MCP_BINARY override executes the supplied path offline', async () => {
  const dir = makeTmp('override');
  const binary = path.join(dir, 'meta-cc-mcp');
  const marker = path.join(dir, 'executed');
  fs.writeFileSync(binary, fakeBinarySource(), { mode: 0o755 });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: makePluginRoot(),
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_MCP_BINARY: binary,
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.ok(fs.existsSync(marker));
});

test('a bundled bin/ (release archive) is preferred over the network', async () => {
  const pluginRoot = makePluginRoot();
  const dir = path.join(pluginRoot, 'bin');
  const marker = path.join(makeTmp('marker'), 'executed');
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, 'meta-cc-mcp'), fakeBinarySource(), { mode: 0o755 });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_MCP_RELEASE_BASE: 'http://127.0.0.1:1',
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.ok(fs.existsSync(marker));
  assert.match(result.stderr, /using bundled binary/);
});

test('a stable install is preferred over the network and reports its version', async () => {
  const pluginRoot = makePluginRoot();
  const stableRoot = makeTmp('stable-root');
  const marker = path.join(makeTmp('marker'), 'executed');
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '4.0.0' });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_RELEASE_BASE: 'http://127.0.0.1:1', // any network attempt would fail
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stderr, /using stable install/);
  assert.match(result.stderr, /version 4\.0\.0/);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'stable\n');
});

test('a stable install does not need a plugin manifest', async () => {
  // The release launcher lives in the stable root; an explicitly installed
  // stable build must start even if no plugin.json can be read.
  const stableRoot = makeTmp('stable-root');
  const marker = path.join(makeTmp('marker'), 'executed');
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '4.1.0' });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: stableRoot, // no .claude-plugin/plugin.json here
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'stable\n');
});

test('the stable install outranks a stale bundled binary in the stable root', async () => {
  // `make install-user` rsyncs bin/meta-cc-mcp into the stable root; after
  // --install-only the new stable copy must win, or the upgrade is silent.
  const stableRoot = makeTmp('stable-root');
  const marker = path.join(makeTmp('marker'), 'executed');
  fs.mkdirSync(path.join(stableRoot, 'bin'), { recursive: true });
  fs.writeFileSync(path.join(stableRoot, 'bin', 'meta-cc-mcp'), markerBinary('bundled'), { mode: 0o755 });
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '5.0.0' });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: stableRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'stable\n');
  assert.match(result.stderr, /using stable install/);
});

test('a checkout launcher keeps its own bundled binary (dev channel)', async () => {
  // A dev checkout (plugin root != stable root) must run its `make stage`
  // binary, even on a host that also has a release install.
  const pluginRoot = makePluginRoot();
  fs.mkdirSync(path.join(pluginRoot, 'bin'), { recursive: true });
  fs.writeFileSync(path.join(pluginRoot, 'bin', 'meta-cc-mcp'), markerBinary('bundled'), { mode: 0o755 });
  const stableRoot = makeTmp('stable-root');
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '5.0.0' });
  const marker = path.join(makeTmp('marker'), 'executed');

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'bundled\n');
  assert.match(result.stderr, /using bundled binary/);
});

test('a checkout with a bundled binary ignores an unusable stable install', async () => {
  // The stable install can never be used from a checkout that has its own
  // bundled build, so a broken release install must not block the dev channel.
  const pluginRoot = makePluginRoot();
  fs.mkdirSync(path.join(pluginRoot, 'bin'), { recursive: true });
  fs.writeFileSync(path.join(pluginRoot, 'bin', 'meta-cc-mcp'), markerBinary('bundled'), { mode: 0o755 });
  const stableRoot = makeTmp('stable-root');
  writeStableInstall(stableRoot, {
    body: markerBinary('stable'),
    digest: sha256(Buffer.from('not the installed bytes')),
  });
  const marker = path.join(makeTmp('marker'), 'executed');

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'bundled\n');
});

test('a tampered stable install fails closed and executes nothing', async () => {
  const pluginRoot = makePluginRoot();
  const stableRoot = makeTmp('stable-root');
  const marker = path.join(makeTmp('marker'), 'executed');
  const body = markerBinary('stable');
  writeStableInstall(stableRoot, { body, digest: sha256(Buffer.from('some other bytes')) });

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: pluginRoot,
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_RELEASE_BASE: 'http://127.0.0.1:1',
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /does not match its recorded sha256/);
  assert.equal(fs.existsSync(marker), false, 'a tampered stable install must never execute');
});

test('an empty stable install fails closed', async () => {
  const stableRoot = makeTmp('stable-root');
  fs.writeFileSync(path.join(stableRoot, 'meta-cc-mcp'), '');
  const marker = path.join(makeTmp('marker'), 'executed');

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: makePluginRoot(),
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
    META_CC_TEST_MARKER: marker,
  }));
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /is empty/);
  assert.equal(fs.existsSync(marker), false);
});

test('META_CC_MCP_BINARY still wins over the stable install (dev channel)', async () => {
  const overrideDir = makeTmp('override');
  const override = path.join(overrideDir, 'meta-cc-mcp');
  fs.writeFileSync(override, markerBinary('override'), { mode: 0o755 });
  const stableRoot = makeTmp('stable-root');
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '5.0.0' });
  const marker = path.join(makeTmp('marker'), 'executed');

  const result = await runLauncher([], baseEnv({
    CLAUDE_PLUGIN_ROOT: makePluginRoot(),
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_BINARY: override,
    META_CC_TEST_MARKER: marker,
  }));
  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(marker, 'utf8'), 'override\n');
});

test('dry run reports the stable install instead of a download', async () => {
  const stableRoot = makeTmp('stable-root');
  writeStableInstall(stableRoot, { body: markerBinary('stable'), version: '6.2.0' });

  const result = await runLauncher(['--dry-run'], baseEnv({
    CLAUDE_PLUGIN_ROOT: makePluginRoot(),
    CLAUDE_PLUGIN_DATA: makeTmp('plugin-data'),
    META_CC_STABLE_ROOT: stableRoot,
    META_CC_MCP_RELEASE_BASE: 'http://127.0.0.1:1',
    META_CC_MCP_FORCE_OS: 'linux',
    META_CC_MCP_FORCE_ARCH: 'x64',
  }));
  assert.equal(result.status, 0, result.stderr);
  const info = JSON.parse(result.stdout.trim());
  assert.equal(info.source, 'stable');
  assert.equal(info.stablePreferred, true);
  assert.equal(info.stableVersion, '6.2.0');
  assert.equal(info.stableBinary, path.join(stableRoot, 'meta-cc-mcp'));
});

test('concurrent first starts download exactly once', async () => {
  const pluginRoot = makePluginRoot();
  const pluginData = makeTmp('plugin-data');
  const binary = Buffer.from(fakeBinarySource());
  const name = assetName(VERSION, LINUX);
  const server = await startReleaseServer({
    assets: new Map([[name, binary]]),
    checksums: checksumLine(binary, name),
    delayMs: 600,
  });
  try {
    const env = baseEnv({
      CLAUDE_PLUGIN_ROOT: pluginRoot,
      CLAUDE_PLUGIN_DATA: pluginData,
      META_CC_MCP_RELEASE_BASE: server.base,
      META_CC_MCP_FORCE_OS: 'linux',
      META_CC_MCP_FORCE_ARCH: 'x64',
      META_CC_TEST_MARKER: path.join(makeTmp('marker'), 'executed'),
    });
    const run = () =>
      new Promise((resolve) => {
        const child = spawn(process.execPath, [LAUNCHER], { env });
        let stderr = '';
        child.stderr.on('data', (chunk) => {
          stderr += chunk;
        });
        child.on('close', (code) => resolve({ code, stderr }));
      });
    const [a, b] = await Promise.all([run(), run()]);
    assert.equal(a.code, 0, a.stderr);
    assert.equal(b.code, 0, b.stderr);
    assert.equal(server.assetRequests().length, 1, `expected one download, saw ${JSON.stringify(server.requests)}`);
  } finally {
    await server.close();
  }
});
