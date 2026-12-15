#!/usr/bin/env node
'use strict';

/**
 * meta-cc MCP launcher (first-run download + verify + cache).
 *
 * Why this file exists: a Claude Code marketplace install copies the plugin's
 * git tree into `~/.claude/plugins/cache/...`. It never runs a build step and
 * never downloads release assets, so a plugin that points `.mcp.json` at a
 * gitignored `bin/meta-cc-mcp` starts with ENOENT and all MCP tools are
 * missing. This launcher makes `.mcp.json` a single cross-platform entry that
 * resolves the right prebuilt release asset on first start, verifies it
 * against the release's `checksums.txt`, and caches it outside the plugin
 * root so plugin updates do not throw the binary away.
 *
 * Contract (see docs/guides/plugin-development.md):
 *   - Node >= 18, no third-party dependencies.
 *   - stdout belongs to the MCP JSON-RPC stream: every log/error goes to
 *     stderr. (`--dry-run` / META_CC_MCP_LAUNCHER_DRY_RUN=1 is the one
 *     exception: it prints one JSON line and never starts the server.)
 *   - Resolution order:
 *       1. META_CC_MCP_BINARY              (offline/dev escape hatch)
 *       2. the version-independent stable install
 *          (<stable-root>/meta-cc-mcp[.exe], written by
 *          `meta-cc-mcp-sync.sh --install-only`) — preferred over a bundled
 *          binary when the launcher itself lives in the stable root, so an
 *          upgraded stable install is never shadowed by a stale copy under
 *          bin/; it is always preferred over the versioned cache
 *       3. ${CLAUDE_PLUGIN_ROOT}/bin/meta-cc-mcp[.exe]  (release archives and
 *          `make stage`/`make install-user` ship the binary there)
 *       4. ${CLAUDE_PLUGIN_DATA}/mcp-bin/v<version>/<platform>/ (warm cache)
 *       5. download + sha256-verify + cache
 *
 *   The stable root is $META_CC_STABLE_ROOT, else $META_CC_SYNC_RELEASE_ROOT
 *   (the installer's knob), else $XDG_DATA_HOME/meta-cc (default
 *   ~/.local/share/meta-cc). Its path carries no version: upgrading means
 *   replacing the file's content, never rewriting a registration row.
 *   - A checksum mismatch, HTTP error, unsupported platform or network
 *     failure prints ONE actionable stderr line and exits non-zero WITHOUT
 *     executing anything.
 *
 * Test-only knobs (never used by a normal install):
 *   META_CC_MCP_RELEASE_BASE    override the release download base URL
 *   META_CC_MCP_FORCE_OS/_ARCH  pretend to be another platform
 *   META_CC_MCP_LOCK_TIMEOUT_MS lock acquisition budget
 */

const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const http = require('node:http');
const https = require('node:https');
const { spawnSync } = require('node:child_process');

const REPO = 'yaleh/meta-cc';
const DEFAULT_RELEASE_BASE = `https://github.com/${REPO}/releases/download`;
const NODE_FLOOR = '>=18';
const DOWNLOAD_TIMEOUT_MS = Number(process.env.META_CC_MCP_DOWNLOAD_TIMEOUT_MS || 120000);
const LOCK_STALE_MS = 5 * 60 * 1000;
const LOCK_POLL_MS = 200;
const MAX_REDIRECTS = 5;

/** platform/arch -> release asset naming (single source for launcher + publisher). */
const PLATFORM_MAP = Object.freeze({
  'linux/x64': Object.freeze({ platform: 'linux-amd64', ext: '' }),
  'linux/arm64': Object.freeze({ platform: 'linux-arm64', ext: '' }),
  'darwin/x64': Object.freeze({ platform: 'darwin-amd64', ext: '' }),
  'darwin/arm64': Object.freeze({ platform: 'darwin-arm64', ext: '' }),
  'win32/x64': Object.freeze({ platform: 'windows-amd64', ext: '.exe' }),
});

const SUPPORTED = Object.keys(PLATFORM_MAP).join(', ');

function resolvePlatform(platform, arch) {
  return PLATFORM_MAP[`${platform}/${arch}`] || null;
}

function bareVersion(version) {
  return String(version).replace(/^v/, '');
}

function tagFor(version) {
  return `v${bareVersion(version)}`;
}

function assetName(version, entry) {
  return `meta-cc-mcp-${tagFor(version)}-${entry.platform}${entry.ext}`;
}

function binaryName(entry) {
  return `meta-cc-mcp${entry.ext}`;
}

/** Parse `sha256sum` output (`<hex>  <name>`); names may carry a leading `*`. */
function parseChecksums(text) {
  const map = new Map();
  for (const raw of String(text).split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) continue;
    const m = /^([0-9a-fA-F]{64})\s+\*?(.+)$/.exec(line);
    if (m) map.set(m[2].trim(), m[1].toLowerCase());
  }
  return map;
}

// Version manifests in resolution order. A Claude Code marketplace install
// carries `.claude-plugin/plugin.json`; a Google Antigravity (agy) plugin
// install carries `.antigravity-plugin/plugin.json` (and may be staged without
// the Claude files); Codex carries `.codex-plugin/plugin.json`; a CodeBuddy
// plugin install carries `.codebuddy-plugin/plugin.json` (CodeBuddy's plugin
// packaging itself is host-specific — this launcher only needs the version).
// Release archives may carry a bare `plugin.json`. All of them name the same
// release, so any one is authoritative.
const VERSION_MANIFESTS = [
  ['.claude-plugin', 'plugin.json'],
  ['.antigravity-plugin', 'plugin.json'],
  ['.codex-plugin', 'plugin.json'],
  ['.codebuddy-plugin', 'plugin.json'],
  ['.', 'plugin.json'],
];

function readPluginVersion(pluginRoot) {
  const tried = [];
  for (const [dir, file] of VERSION_MANIFESTS) {
    const manifestPath = path.join(pluginRoot, dir, file);
    tried.push(manifestPath);
    let parsed;
    try {
      parsed = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
    } catch {
      continue; // missing/unreadable/invalid manifest: try the next layout
    }
    if (parsed && typeof parsed.version === 'string' && parsed.version.trim()) {
      return parsed.version.trim();
    }
  }
  throw new Error(
    `cannot read a plugin version from ${tried.join(' or ')}: ` +
      'no manifest carries a non-empty "version" field',
  );
}

function pluginDataRoot() {
  if (process.env.CLAUDE_PLUGIN_DATA) return process.env.CLAUDE_PLUGIN_DATA;
  const xdg = process.env.XDG_DATA_HOME;
  const base = xdg && xdg.trim() ? xdg : path.join(os.homedir(), '.local', 'share');
  return path.join(base, 'meta-cc', 'plugin-data');
}

function cacheDirFor(version, platformLabel) {
  return path.join(pluginDataRoot(), 'mcp-bin', tagFor(version), platformLabel);
}

/**
 * Version-independent stable install root. `meta-cc-mcp-sync.sh --install-only`
 * writes `<root>/meta-cc-mcp` plus `.version`/`.sha256` sidecars (and a copy of
 * this launcher under `<root>/scripts/`), so a registration row can point at a
 * path that never changes across upgrades.
 */
function stableInstallRoot() {
  const explicit = process.env.META_CC_STABLE_ROOT || process.env.META_CC_SYNC_RELEASE_ROOT;
  if (explicit && String(explicit).trim()) return path.resolve(String(explicit).trim());
  const xdg = process.env.XDG_DATA_HOME;
  const base = xdg && xdg.trim() ? xdg : path.join(os.homedir(), '.local', 'share');
  return path.join(base, 'meta-cc');
}

function readTrimmed(filePath) {
  try {
    return fs.readFileSync(filePath, 'utf8').trim();
  } catch {
    return '';
  }
}

/**
 * True when `a` and `b` name the same directory.
 *
 * Node resolves a module's `__dirname` to its realpath, while a caller-supplied
 * root (META_CC_STABLE_ROOT, $HOME-derived) keeps the spelling it was given. On
 * a host whose home is a symlink (`/home/u -> /data/home/u`) those strings
 * differ while naming one directory, so compare realpaths. Falling back to the
 * lexical path keeps a not-yet-created root comparable.
 */
function sameRoot(a, b) {
  const real = (value) => {
    try {
      return fs.realpathSync(value);
    } catch {
      return path.resolve(value);
    }
  };
  try {
    return real(a) === real(b);
  } catch {
    return false;
  }
}

/**
 * Inspect the stable install for `entry`.
 *
 * Returns null when it is absent. A present-but-unusable copy fails closed: an
 * empty file, or bytes that contradict the `.sha256` sidecar written by
 * `--install-only`, is a tampered/incomplete install. Falling back to the
 * versioned cache there would be exactly the silent-old-version failure this
 * path exists to prevent, so the launcher refuses instead.
 */
function stableInstall(entry) {
  const binary = path.join(stableInstallRoot(), binaryName(entry));
  let stat;
  try {
    stat = fs.statSync(binary);
  } catch {
    return null; // absent: not an install
  }
  if (!stat.isFile()) {
    throw new Error(
      `stable install ${binary} is not a regular file; rerun meta-cc-mcp-sync.sh --install-only`,
    );
  }
  if (stat.size === 0) {
    throw new Error(`stable install ${binary} is empty; rerun meta-cc-mcp-sync.sh --install-only`);
  }
  const version = readTrimmed(`${binary}.version`) || null;
  const recorded = readTrimmed(`${binary}.sha256`).toLowerCase();
  if (recorded && !/^[0-9a-f]{64}$/.test(recorded)) {
    throw new Error(
      `stable install sidecar ${binary}.sha256 is malformed; rerun meta-cc-mcp-sync.sh --install-only`,
    );
  }
  if (recorded) {
    const actual = sha256File(binary);
    if (actual !== recorded) {
      throw new Error(
        `stable install ${binary} does not match its recorded sha256 ` +
          `(recorded ${recorded}, actual ${actual}). It was modified or copied incompletely; ` +
          `rerun meta-cc-mcp-sync.sh --install-only, then --verify-install.`,
      );
    }
  }
  return { binary, version, sha256: recorded || null };
}

function releaseBase() {
  const raw = process.env.META_CC_MCP_RELEASE_BASE || DEFAULT_RELEASE_BASE;
  return raw.replace(/\/+$/, '');
}

function releaseUrl(version, fileName) {
  return `${releaseBase()}/${tagFor(version)}/${fileName}`;
}

function sha256File(filePath) {
  return crypto.createHash('sha256').update(fs.readFileSync(filePath)).digest('hex');
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/**
 * GET a URL and stream the body to `destPath` (following redirects).
 * Resolves with the final HTTP status code; rejects on transport errors and
 * non-2xx responses with a message naming the URL.
 */
function downloadTo(url, destPath, redirects = 0) {
  return new Promise((resolve, reject) => {
    let parsed;
    try {
      parsed = new URL(url);
    } catch (err) {
      reject(new Error(`invalid URL ${url}: ${err.message}`));
      return;
    }
    const client = parsed.protocol === 'http:' ? http : https;
    const req = client.get(parsed, { timeout: DOWNLOAD_TIMEOUT_MS }, (res) => {
      const status = res.statusCode || 0;
      if (status >= 300 && status < 400 && res.headers.location) {
        res.resume();
        if (redirects >= MAX_REDIRECTS) {
          reject(new Error(`too many redirects (>${MAX_REDIRECTS}) fetching ${url}`));
          return;
        }
        const next = new URL(res.headers.location, parsed).toString();
        downloadTo(next, destPath, redirects + 1).then(resolve, reject);
        return;
      }
      if (status !== 200) {
        res.resume();
        reject(new Error(`HTTP ${status} fetching ${url}`));
        return;
      }
      const out = fs.createWriteStream(destPath, { mode: 0o600 });
      res.pipe(out);
      out.on('finish', () => out.close(() => resolve(status)));
      out.on('error', (err) => {
        res.destroy();
        reject(new Error(`writing ${destPath}: ${err.message}`));
      });
      res.on('error', (err) => {
        out.destroy();
        reject(new Error(`reading ${url}: ${err.message}`));
      });
    });
    req.on('timeout', () => {
      req.destroy(new Error(`timeout after ${DOWNLOAD_TIMEOUT_MS}ms fetching ${url}`));
    });
    req.on('error', (err) => reject(new Error(`network error fetching ${url}: ${err.message}`)));
  });
}

async function fetchText(url) {
  const tmp = path.join(os.tmpdir(), `meta-cc-checksums-${process.pid}-${crypto.randomBytes(4).toString('hex')}`);
  try {
    await downloadTo(url, tmp);
    return fs.readFileSync(tmp, 'utf8');
  } finally {
    try {
      fs.unlinkSync(tmp);
    } catch {
      /* best effort */
    }
  }
}

/** Serialize download+cache across concurrent sessions; stale locks are reclaimed. */
async function withLock(lockPath, fn) {
  const budget = Number(process.env.META_CC_MCP_LOCK_TIMEOUT_MS || 120000);
  const deadline = Date.now() + budget;
  let fd = null;
  for (;;) {
    try {
      fd = fs.openSync(lockPath, 'wx');
      fs.writeFileSync(fd, String(process.pid));
      break;
    } catch (err) {
      if (err.code !== 'EEXIST') throw new Error(`cannot create lock ${lockPath}: ${err.message}`);
      let stale = false;
      try {
        stale = Date.now() - fs.statSync(lockPath).mtimeMs > LOCK_STALE_MS;
      } catch {
        continue; // lock vanished between open and stat — retry immediately
      }
      if (stale) {
        try {
          fs.unlinkSync(lockPath);
        } catch {
          /* another process won the race */
        }
        continue;
      }
      if (Date.now() > deadline) {
        throw new Error(`timed out waiting for download lock ${lockPath} (another session may be stuck; delete the file to retry)`);
      }
      await sleep(LOCK_POLL_MS);
    }
  }
  try {
    return await fn();
  } finally {
    try {
      fs.closeSync(fd);
    } catch {
      /* ignore */
    }
    try {
      fs.unlinkSync(lockPath);
    } catch {
      /* ignore */
    }
  }
}

/** True when the cached binary and its sidecar digest agree. */
function cacheIsWarm(binPath, sidecarPath) {
  try {
    const recorded = fs.readFileSync(sidecarPath, 'utf8').trim().toLowerCase();
    if (!/^[0-9a-f]{64}$/.test(recorded)) return false;
    if (!fs.statSync(binPath).isFile()) return false;
    return sha256File(binPath) === recorded;
  } catch {
    return false;
  }
}

async function ensureCached(version, entry) {
  const dir = cacheDirFor(version, entry.platform);
  const binPath = path.join(dir, binaryName(entry));
  const sidecarPath = `${binPath}.sha256`;
  if (cacheIsWarm(binPath, sidecarPath)) return { binary: binPath, cacheHit: true };

  fs.mkdirSync(dir, { recursive: true, mode: 0o755 });
  const lockPath = path.join(dir, '.download.lock');
  return withLock(lockPath, async () => {
    // Another session may have finished while we waited for the lock.
    if (cacheIsWarm(binPath, sidecarPath)) return { binary: binPath, cacheHit: true };

    const name = assetName(version, entry);
    const checksums = parseChecksums(await fetchText(releaseUrl(version, 'checksums.txt')));
    const expected = checksums.get(name);
    if (!expected) {
      throw new Error(
        `${tagFor(version)}/checksums.txt has no entry for ${name}; ` +
          `this release does not publish a binary for ${entry.platform}. ` +
          `Set META_CC_MCP_BINARY to a local meta-cc-mcp binary to run offline.`,
      );
    }

    const tmpPath = path.join(dir, `.${name}.${process.pid}.${crypto.randomBytes(4).toString('hex')}.tmp`);
    try {
      await downloadTo(releaseUrl(version, name), tmpPath);
      const actual = sha256File(tmpPath);
      if (actual !== expected) {
        throw new Error(
          `checksum mismatch for ${name}: expected ${expected}, got ${actual}. ` +
            `Refusing to execute an unverified binary; delete ${dir} and retry.`,
        );
      }
      fs.chmodSync(tmpPath, 0o755);
      fs.renameSync(tmpPath, binPath);
      fs.writeFileSync(sidecarPath, `${actual}\n`);
    } finally {
      try {
        fs.unlinkSync(tmpPath);
      } catch {
        /* renamed or never created */
      }
    }
    return { binary: binPath, cacheHit: false };
  });
}

function bundledBinary(pluginRoot, entry) {
  const candidate = path.join(pluginRoot, 'bin', binaryName(entry));
  try {
    if (fs.statSync(candidate).isFile()) return candidate;
  } catch {
    /* not present */
  }
  return null;
}

/** Resolve everything without downloading; used by --dry-run and the main path. */
function describePlan(pluginRoot, entry, version, stable = null, preferStable = false) {
  const bundle = bundledBinary(pluginRoot, entry);
  const dir = cacheDirFor(version, entry.platform);
  const cached = path.join(dir, binaryName(entry));
  const source = preferStable
    ? 'stable'
    : bundle
      ? 'bundled'
      : cacheIsWarm(cached, `${cached}.sha256`)
        ? 'cache'
        : 'download';
  return {
    pluginRoot,
    version,
    tag: tagFor(version),
    platform: entry.platform,
    releaseBase: releaseBase(),
    asset: assetName(version, entry),
    stableRoot: stableInstallRoot(),
    stableBinary: stable ? stable.binary : null,
    stableVersion: stable ? stable.version : null,
    stablePreferred: preferStable,
    bundledBinary: bundle,
    cacheDir: dir,
    cachePath: cached,
    cacheHit: cacheIsWarm(cached, `${cached}.sha256`),
    source,
    nodeFloor: NODE_FLOOR,
  };
}

function runBinary(binary, args) {
  const result = spawnSync(binary, args, { stdio: 'inherit', env: process.env });
  if (result.error) {
    throw new Error(`failed to execute ${binary}: ${result.error.message}`);
  }
  if (result.signal) {
    process.exit(128 + (os.constants.signals[result.signal] || 0));
  }
  process.exit(typeof result.status === 'number' ? result.status : 1);
}

function fail(message) {
  process.stderr.write(`meta-cc launcher: ${message}\n`);
  process.exit(2);
}

async function main(argv) {
  const dryRun = argv.includes('--dry-run') || process.env.META_CC_MCP_LAUNCHER_DRY_RUN === '1';
  const forwardArgs = argv.filter((a) => a !== '--dry-run');
  const pluginRoot = process.env.CLAUDE_PLUGIN_ROOT
    ? path.resolve(process.env.CLAUDE_PLUGIN_ROOT)
    : path.resolve(__dirname, '..');

  // 1. Explicit override: works offline and on any platform.
  const override = process.env.META_CC_MCP_BINARY;
  if (override) {
    const abs = path.resolve(override);
    if (!fs.existsSync(abs)) {
      throw new Error(`META_CC_MCP_BINARY points at ${abs}, which does not exist`);
    }
    if (dryRun) {
      process.stdout.write(
        `${JSON.stringify({ version: null, platform: 'override', source: 'env', binary: abs, cacheHit: false })}\n`,
      );
      return;
    }
    runBinary(abs, forwardArgs);
    return;
  }

  const osName = process.env.META_CC_MCP_FORCE_OS || process.platform;
  const arch = process.env.META_CC_MCP_FORCE_ARCH || process.arch;
  const entry = resolvePlatform(osName, arch);
  if (!entry) {
    throw new Error(
      `unsupported platform ${osName}/${arch}; supported: ${SUPPORTED}. ` +
        `Set META_CC_MCP_BINARY to a local meta-cc-mcp binary to run offline, ` +
        `or install via a release archive for this platform.`,
    );
  }

  // 2. The version-independent stable install. It is checked before the plugin
  //    version is needed on purpose: an explicitly installed build must not
  //    depend on the manifest that happens to ship with this plugin copy.
  const bundled = bundledBinary(pluginRoot, entry);
  // A checkout/dev launcher (plugin root != stable root) keeps using its own
  // bundled `make stage` binary. The launcher that lives IN the stable root is
  // the release launcher: there the stable install must win over a stale copy
  // under bin/ (which `make install-user` leaves from an earlier run). Only
  // inspect the stable install when it can actually be used, so a checkout is
  // never blocked by an unrelated broken release install.
  const stableRelevant = !bundled || sameRoot(pluginRoot, stableInstallRoot());
  const stable = stableRelevant ? stableInstall(entry) : null;
  const preferStable = Boolean(stable);

  if (dryRun) {
    let version;
    try {
      version = readPluginVersion(pluginRoot);
    } catch (err) {
      if (!preferStable) throw err;
      version = stable.version; // the stable install does not need a manifest
    }
    const plan = describePlan(pluginRoot, entry, version, stable, preferStable);
    process.stdout.write(`${JSON.stringify(plan)}\n`);
    return;
  }

  if (preferStable) {
    process.stderr.write(
      `meta-cc launcher: using stable install ${stable.binary}` +
        `${stable.version ? ` (version ${stable.version})` : ''}\n`,
    );
    runBinary(stable.binary, forwardArgs);
    return;
  }

  // 3. A bundled binary (release archive / `make stage`) wins over the network:
  //    it is the exact artifact that shipped with this plugin version.
  if (bundled) {
    process.stderr.write(`meta-cc launcher: using bundled binary ${bundled}\n`);
    runBinary(bundled, forwardArgs);
    return;
  }

  // 4/5. Warm cache, else download + verify + cache.
  const version = readPluginVersion(pluginRoot);
  const plan = describePlan(pluginRoot, entry, version, stable, false);
  const { binary, cacheHit } = await ensureCached(version, entry);
  process.stderr.write(
    cacheHit
      ? `meta-cc launcher: using cached binary ${binary}\n`
      : `meta-cc launcher: downloaded and verified ${plan.asset} -> ${binary}\n`,
  );
  runBinary(binary, forwardArgs);
}

if (require.main === module) {
  main(process.argv.slice(2)).catch((err) => fail(err && err.message ? err.message : String(err)));
}

module.exports = {
  REPO,
  DEFAULT_RELEASE_BASE,
  NODE_FLOOR,
  PLATFORM_MAP,
  VERSION_MANIFESTS,
  resolvePlatform,
  tagFor,
  assetName,
  binaryName,
  parseChecksums,
  cacheIsWarm,
  cacheDirFor,
  stableInstallRoot,
  stableInstall,
  releaseUrl,
  describePlan,
  readPluginVersion,
};
