#!/usr/bin/env node
'use strict';

/**
 * meta-cc agy MCP configuration engine.
 *
 * Reads and writes the MCP configuration files that Google Antigravity (agy)
 * documents for its two MCP scopes:
 *
 *   user      $HOME/.gemini/config/mcp_config.json   (session-wide)
 *   workspace <workspace>/.agents/mcp_config.json     (workspace sessions)
 *
 * Both files share the documented `{"mcpServers": {"<name>": {...}}}` schema,
 * the same schema `agy mcp add` writes. This engine exists instead of
 * shelling out to `agy mcp add` so the installer can (a) refuse to overwrite
 * an entry it does not manage, (b) leave every other key byte-semantically
 * unchanged, (c) write atomically, and (d) be tested without the agy CLI.
 *
 * Managed entry signature: command=node, env.META_CC_HOST=agy, non-empty args.
 * A same-named entry outside that signature is foreign and is never replaced
 * or removed without --force.
 *
 * Channel marker: `--env META_CC_MCP_BINARY=<path>` marks the row as the dev
 * channel (the launcher runs that checkout HEAD build); `--unset-env
 * META_CC_MCP_BINARY` restores the release channel (the launcher resolves the
 * stable install). Both only touch the managed row and preserve every other
 * env key the user added.
 *
 * Exit codes: 0 ok/no-op, 1 usage, 2 unreadable or malformed config,
 *             3 foreign entry refused, 4 launcher missing, 5 check failed.
 *
 * This file is invoked by install-agy-mcp.sh / uninstall-agy-mcp.sh /
 * test-agy-mcp.sh; it is not a user-facing entry point.
 */

const fs = require('node:fs');
const path = require('node:path');

const HOST_ENV = 'META_CC_HOST';
const HOST_VALUE = 'agy';
const ACTIONS = new Set(['install', 'uninstall', 'check']);

function usage(message) {
  if (message) process.stderr.write(`agy-mcp-config: ${message}\n`);
  process.stderr.write(
    'usage: agy-mcp-config.js --action install|uninstall|check --config PATH ' +
      '[--name NAME] [--launcher PATH] [--force] [--dry-run] [--json]\n',
  );
  process.exit(1);
}

function fail(code, message) {
  process.stderr.write(`agy-mcp-config: ${message}\n`);
  process.exit(code);
}

function parseArgs(argv) {
  const opts = {
    action: '',
    config: '',
    name: 'meta-cc',
    launcher: '',
    force: false,
    dryRun: false,
    json: false,
    env: [],
    unsetEnv: [],
  };
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    switch (arg) {
      case '--action':
        opts.action = argv[++i] || '';
        break;
      case '--config':
        opts.config = argv[++i] || '';
        break;
      case '--name':
        opts.name = argv[++i] || '';
        break;
      case '--launcher':
        opts.launcher = argv[++i] || '';
        break;
      case '--env': {
        const pair = argv[++i] || '';
        const at = pair.indexOf('=');
        if (at <= 0) usage('--env requires KEY=VALUE');
        opts.env.push([pair.slice(0, at), pair.slice(at + 1)]);
        break;
      }
      case '--unset-env': {
        const key = argv[++i] || '';
        if (!key) usage('--unset-env requires a KEY');
        if (key === HOST_ENV) {
          usage(`--unset-env must not remove ${HOST_ENV}; it marks this tool's own row`);
        }
        opts.unsetEnv.push(key);
        break;
      }
      case '--force':
        opts.force = true;
        break;
      case '--dry-run':
        opts.dryRun = true;
        break;
      case '--json':
        opts.json = true;
        break;
      case '-h':
      case '--help':
        usage();
        break;
      default:
        usage(`unknown argument: ${arg}`);
    }
  }
  if (!ACTIONS.has(opts.action)) usage(`--action must be one of ${[...ACTIONS].join(', ')}`);
  if (!opts.config) usage('--config is required');
  if (!opts.name) usage('--name must not be empty');
  if (opts.action !== 'install' && (opts.env.length || opts.unsetEnv.length)) {
    usage('--env / --unset-env are only meaningful with --action install');
  }
  return opts;
}

function readConfig(configPath) {
  let text;
  try {
    text = fs.readFileSync(configPath, 'utf8');
  } catch (error) {
    if (error.code === 'ENOENT') return { config: {}, existed: false };
    fail(2, `cannot read ${configPath}: ${error.message}`);
  }
  if (!text.trim()) return { config: {}, existed: true };
  let parsed;
  try {
    parsed = JSON.parse(text);
  } catch (error) {
    fail(2, `refusing to modify ${configPath}: invalid JSON (${error.message}); fix it by hand first`);
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    fail(2, `refusing to modify ${configPath}: top-level JSON value is not an object`);
  }
  return { config: parsed, existed: true };
}

function readServers(config, configPath) {
  const value = config.mcpServers;
  if (value === undefined) return {};
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    fail(2, `refusing to modify ${configPath}: "mcpServers" is not an object`);
  }
  return value;
}

function isObject(value) {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

/** True when this entry is one this tool created and may therefore replace. */
function isManaged(entry) {
  return (
    isObject(entry) &&
    entry.command === 'node' &&
    Array.isArray(entry.args) &&
    entry.args.length > 0 &&
    isObject(entry.env) &&
    entry.env[HOST_ENV] === HOST_VALUE
  );
}

/** Our managed keys win; any extra keys a user added are preserved. */
function mergedEntry(existing, launcher, opts) {
  const base = isObject(existing) ? existing : {};
  const env = { ...(isObject(base.env) ? base.env : {}), [HOST_ENV]: HOST_VALUE };
  for (const key of opts.unsetEnv || []) delete env[key];
  for (const [key, value] of opts.env || []) env[key] = value;
  return {
    ...base,
    args: [launcher],
    command: 'node',
    disabled: false,
    env,
  };
}

function sameJson(a, b) {
  return JSON.stringify(a) === JSON.stringify(b);
}

function writeAtomic(configPath, config) {
  const dir = path.dirname(configPath);
  fs.mkdirSync(dir, { recursive: true });
  let mode = 0o644;
  try {
    mode = fs.statSync(configPath).mode & 0o777;
  } catch {
    /* new file: default mode */
  }
  const tmp = path.join(dir, `.${path.basename(configPath)}.${process.pid}.${Date.now()}.tmp`);
  const body = `${JSON.stringify(config, null, 2)}\n`;
  const fd = fs.openSync(tmp, 'w', mode);
  try {
    fs.writeFileSync(fd, body);
    fs.fsyncSync(fd);
  } finally {
    fs.closeSync(fd);
  }
  fs.renameSync(tmp, configPath);
}

function backup(configPath) {
  const target = `${configPath}.meta-cc-backup-${Date.now()}`;
  fs.copyFileSync(configPath, target);
  return target;
}

function report(opts, payload) {
  if (opts.json) {
    process.stdout.write(`${JSON.stringify(payload, null, 2)}\n`);
    return;
  }
  for (const line of payload.messages || []) process.stdout.write(`${line}\n`);
}

function install(opts) {
  const launcher = path.resolve(opts.launcher);
  let stat;
  try {
    stat = fs.statSync(launcher);
  } catch {
    fail(4, `launcher not found: ${launcher}`);
  }
  if (!stat.isFile()) fail(4, `launcher is not a regular file: ${launcher}`);

  const { config } = readConfig(opts.config);
  const entries = readServers(config, opts.config);
  const existing = entries[opts.name];
  if (existing !== undefined && !isManaged(existing) && !opts.force) {
    fail(
      3,
      `refusing to replace the existing unmanaged "${opts.name}" entry in ${opts.config}; ` +
        'inspect it, then re-run with --force to replace it (a timestamped backup is written)',
    );
  }

  const nextEntry = mergedEntry(existing, launcher, opts);
  if (existing !== undefined && sameJson(existing, nextEntry)) {
    report(opts, {
      action: 'install',
      ok: true,
      changed: false,
      config: opts.config,
      name: opts.name,
      launcher,
      messages: [`"${opts.name}" is already installed and up to date in ${opts.config}`],
    });
    return;
  }

  const changes = existing === undefined ? 'added' : 'updated';
  if (opts.dryRun) {
    report(opts, {
      action: 'install',
      ok: true,
      changed: false,
      dryRun: true,
      config: opts.config,
      name: opts.name,
      launcher,
      entry: nextEntry,
      messages: [`would ${changes === 'added' ? 'add' : 'update'} "${opts.name}" in ${opts.config} (dry run)`],
    });
    return;
  }

  let backupPath = null;
  if (existing !== undefined && !isManaged(existing) && opts.force) {
    backupPath = backup(opts.config);
  }
  entries[opts.name] = nextEntry;
  config.mcpServers = entries;
  writeAtomic(opts.config, config);
  report(opts, {
    action: 'install',
    ok: true,
    changed: true,
    config: opts.config,
    name: opts.name,
    launcher,
    backup: backupPath,
    messages: [
      `${changes === 'added' ? 'Added' : 'Updated'} "${opts.name}" in ${opts.config}`,
      `  command: node ${launcher}`,
      `  env:     ${HOST_ENV}=${HOST_VALUE}`,
      ...(backupPath ? [`  backup:  ${backupPath}`] : []),
      'Restart any running agy session to pick up the new server.',
    ],
  });
}

function uninstall(opts) {
  const { config, existed } = readConfig(opts.config);
  if (!existed) {
    report(opts, {
      action: 'uninstall',
      ok: true,
      changed: false,
      config: opts.config,
      name: opts.name,
      messages: [`nothing to remove: ${opts.config} does not exist`],
    });
    return;
  }
  const entries = readServers(config, opts.config);
  const existing = entries[opts.name];
  if (existing === undefined) {
    report(opts, {
      action: 'uninstall',
      ok: true,
      changed: false,
      config: opts.config,
      name: opts.name,
      messages: [`nothing to remove: "${opts.name}" is not configured in ${opts.config}`],
    });
    return;
  }
  if (!isManaged(existing) && !opts.force) {
    fail(
      3,
      `refusing to remove the unmanaged "${opts.name}" entry in ${opts.config}; ` +
        'inspect it, then re-run with --force to remove it',
    );
  }
  if (opts.dryRun) {
    report(opts, {
      action: 'uninstall',
      ok: true,
      changed: false,
      dryRun: true,
      config: opts.config,
      name: opts.name,
      messages: [`would remove "${opts.name}" from ${opts.config} (dry run)`],
    });
    return;
  }
  delete entries[opts.name];
  config.mcpServers = entries;
  writeAtomic(opts.config, config);
  report(opts, {
    action: 'uninstall',
    ok: true,
    changed: true,
    config: opts.config,
    name: opts.name,
    messages: [`Removed "${opts.name}" from ${opts.config}; every other entry was left untouched.`],
  });
}

function check(opts) {
  const { config, existed } = readConfig(opts.config);
  if (!existed) fail(5, `not installed: ${opts.config} does not exist`);
  const entries = readServers(config, opts.config);
  const entry = entries[opts.name];
  if (entry === undefined) fail(5, `not installed: "${opts.name}" is not configured in ${opts.config}`);
  if (!isManaged(entry)) {
    fail(5, `"${opts.name}" in ${opts.config} is not a managed agy entry (want command=node and ${HOST_ENV}=${HOST_VALUE})`);
  }
  const launcher = path.resolve(entry.args[0]);
  if (!fs.existsSync(launcher)) fail(5, `"${opts.name}" points at a missing launcher: ${launcher}`);
  if (!fs.statSync(launcher).isFile()) fail(5, `"${opts.name}" launcher is not a regular file: ${launcher}`);
  report(opts, {
    action: 'check',
    ok: true,
    changed: false,
    config: opts.config,
    name: opts.name,
    launcher,
    entry,
    messages: [`OK: "${opts.name}" in ${opts.config} -> node ${launcher} (${HOST_ENV}=${HOST_VALUE})`],
  });
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  if (opts.action === 'install') install(opts);
  else if (opts.action === 'uninstall') uninstall(opts);
  else check(opts);
}

main();
