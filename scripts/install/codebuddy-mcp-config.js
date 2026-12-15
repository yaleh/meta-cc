#!/usr/bin/env node
'use strict';

/**
 * meta-cc CodeBuddy MCP configuration engine.
 *
 * CodeBuddy reads stdio MCP servers from a JSON config shaped
 * `{"mcpServers": {"<name>": {"type": "stdio", "command", "args", "env"}}, ...}`
 * (user scope: $HOME/.codebuddy/.mcp.json). This engine exists instead of
 * shelling out to a CodeBuddy CLI verb so the installer can (a) refuse to
 * overwrite an entry it does not manage, (b) leave every unrelated server and
 * unknown top-level key unchanged, (c) write atomically, and (d) be tested
 * without CodeBuddy installed.
 *
 * Managed entry signature: command=node, non-empty args,
 * env.META_CC_HOST=codebuddy. A same-named entry outside that signature is
 * foreign and is never replaced or removed without --force.
 *
 * Channel marker: `--env META_CC_MCP_BINARY=<path>` marks the row as the dev
 * channel (the launcher runs that checkout HEAD build); `--unset-env
 * META_CC_MCP_BINARY` restores the release channel (the launcher resolves the
 * stable install). Both only touch the managed row and preserve every other
 * env key the user added.
 *
 * Plugin boundary: CodeBuddy's plugin packaging (`known_marketplaces.json`,
 * `.codebuddy-plugin/`) is host-specific and has no published contract for
 * registering a locally built plugin, so meta-cc ships no `.codebuddy-plugin/`
 * assets. Only the MCP registration row is managed here.
 *
 * Exit codes: 0 ok/no-op, 1 usage, 2 unreadable or malformed config,
 *             3 foreign entry refused, 4 launcher missing, 5 check failed.
 *
 * Invoked by install-codebuddy-mcp.sh / uninstall-codebuddy-mcp.sh /
 * test-codebuddy-mcp.sh; not a user-facing entry point.
 */

const fs = require('node:fs');
const path = require('node:path');

const HOST_ENV = 'META_CC_HOST';
const HOST_VALUE = 'codebuddy';
const ACTIONS = new Set(['install', 'uninstall', 'check']);

function usage(message) {
  if (message) process.stderr.write(`codebuddy-mcp-config: ${message}\n`);
  process.stderr.write(
    'usage: codebuddy-mcp-config.js --action install|uninstall|check --config PATH ' +
      '[--name NAME] [--launcher PATH] [--force] [--dry-run] [--json]\n',
  );
  process.exit(1);
}

function fail(code, message) {
  process.stderr.write(`codebuddy-mcp-config: ${message}\n`);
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
    switch (argv[i]) {
      case '--action': opts.action = argv[++i] || ''; break;
      case '--config': opts.config = argv[++i] || ''; break;
      case '--name': opts.name = argv[++i] || ''; break;
      case '--launcher': opts.launcher = argv[++i] || ''; break;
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
        if (key === HOST_ENV) usage(`--unset-env must not remove ${HOST_ENV}; it marks this tool's own row`);
        opts.unsetEnv.push(key);
        break;
      }
      case '--force': opts.force = true; break;
      case '--dry-run': opts.dryRun = true; break;
      case '--json': opts.json = true; break;
      case '-h':
      case '--help': usage(); break;
      default: usage(`unknown argument: ${argv[i]}`);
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

function isObject(value) {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

function readServers(config, configPath) {
  const value = config.mcpServers;
  if (value === undefined) return {};
  if (!isObject(value)) fail(2, `refusing to modify ${configPath}: "mcpServers" is not an object`);
  return value;
}

/** Absent -> null; anything other than an array of strings is refused. */
function readDisabled(config, configPath) {
  const value = config.disabledMcpServers;
  if (value === undefined) return null;
  if (!Array.isArray(value) || value.some((name) => typeof name !== 'string')) {
    fail(2, `refusing to modify ${configPath}: "disabledMcpServers" is not an array of strings`);
  }
  return value;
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
    type: 'stdio',
    command: 'node',
    args: [launcher],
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
  const disabled = readDisabled(config, opts.config);
  const nextDisabled = disabled && disabled.includes(opts.name) ? disabled.filter((n) => n !== opts.name) : disabled;
  const entryChanged = existing === undefined || !sameJson(existing, nextEntry);
  const disabledChanged = disabled !== null && nextDisabled !== disabled;

  if (!entryChanged && !disabledChanged) {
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
      messages: [`would add or update "${opts.name}" in ${opts.config} (dry run)`],
    });
    return;
  }

  let backupPath = null;
  if (existing !== undefined && !isManaged(existing) && opts.force) backupPath = backup(opts.config);
  entries[opts.name] = nextEntry;
  config.mcpServers = entries;
  if (nextDisabled !== null) config.disabledMcpServers = nextDisabled;
  writeAtomic(opts.config, config);
  report(opts, {
    action: 'install',
    ok: true,
    changed: true,
    config: opts.config,
    name: opts.name,
    launcher,
    entry: nextEntry,
    backup: backupPath,
    messages: [
      `${existing === undefined ? 'Added' : 'Updated'} "${opts.name}" in ${opts.config}`,
      `  type:    stdio`,
      `  command: node ${launcher}`,
      `  env:     ${HOST_ENV}=${HOST_VALUE}`,
      ...(backupPath ? [`  backup:  ${backupPath}`] : []),
      'Restart any running CodeBuddy session to pick up the new server.',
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
  const disabled = readDisabled(config, opts.config);
  const listedAsDisabled = disabled !== null && disabled.includes(opts.name);
  if (existing === undefined && !listedAsDisabled) {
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
  if (existing !== undefined && !isManaged(existing) && !opts.force) {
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
  if (existing !== undefined) delete entries[opts.name];
  config.mcpServers = entries;
  if (listedAsDisabled) config.disabledMcpServers = disabled.filter((n) => n !== opts.name);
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
    fail(5, `"${opts.name}" in ${opts.config} is not a managed CodeBuddy entry (want command=node and ${HOST_ENV}=${HOST_VALUE})`);
  }
  const disabled = readDisabled(config, opts.config);
  if (disabled !== null && disabled.includes(opts.name)) {
    fail(5, `"${opts.name}" is listed in disabledMcpServers in ${opts.config}; CodeBuddy will not start it`);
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
