#!/usr/bin/env node
/**
 * One-time setup for a new project created from this template.
 *
 *   node scripts/init-template.mjs --name my-app [--title "My App"] [--remove-example]
 *
 * It renames the project, writes .env files with fresh random secrets, removes
 * template-only parts (this script, its CI job and docs) and, with
 * --remove-example, the sample "Berita" domain. Then it installs dependencies
 * and regenerates the generated files. Run it once, right after copying the
 * template, on a clean git working tree: review the result with `git diff`,
 * undo it with `git restore . && git clean -fd`.
 *
 * Code that belongs to the example is fenced by lines that contain only a
 * comment with `template-example:start` / `template-example:end`
 * (`// …`, `{/* … *\/}`, `# …`, `-- …` or `<!-- … -->`); `template-only:start/end`
 * fences what only the template repository needs.
 */
import { spawnSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import {
  existsSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import path from 'node:path';
import { createInterface } from 'node:readline/promises';
import { parseArgs } from 'node:util';

const ROOT = path.resolve(import.meta.dirname, '..');
const SELF = path.relative(ROOT, import.meta.filename).split(path.sep).join('/');

const USAGE = `Usage: node scripts/init-template.mjs --name <kebab-name> [options]

  --name <name>       Project name, kebab-case (e.g. my-shop). Required.
  --title <title>     Display name (default: from --name, e.g. "My Shop").
  --remove-example    Remove the sample "Berita" domain (API, tables, UI, tests).
  --skip-install      Do not run npm install / go mod tidy (generated files are
                      not refreshed).
  --yes               Do not ask for confirmation.
  --force             Run even if the git working tree is not clean.
  --help              Show this help.`;

/** Paths that exist only for the sample domain, removed by --remove-example. */
const EXAMPLE_PATHS = [
  'backend/internal/berita',
  'backend/e2e/berita_test.go',
  'frontend/src/components/BeritaModal.tsx',
  'frontend/src/components/BeritaSection.tsx',
  'frontend/src/components/CmsDashboardModal.tsx',
  'frontend/src/components/EditBeritaModal.tsx',
  'frontend/src/components/Hero.tsx',
  'frontend/src/constants',
  'frontend/src/hooks/useBerita.ts',
  'frontend/src/services/api.ts',
  'frontend/src/services/api.test.ts',
  'frontend/src/types/berita.ts',
  'frontend/src/utils/media.ts',
  'frontend/src/utils/reading-time.ts',
];

const SKIP_DIRS = new Set(['.git', 'node_modules', 'dist', 'generated', 'backups', 'coverage']);
const BINARY_EXT = /\.(png|jpe?g|gif|webp|ico|svg|woff2?|ttf|eot|pdf|zip|gz)$/i;
// A whole line that is only a comment holding the marker, in any comment style.
const MARKER =
  /^\s*(?:\/\/|#|--|<!--|\{\/\*|\/\*)\s*template-(only|example):(start|end)\s*(?:\*\/\}|-->|\*\/)?\s*$/;

function fail(message) {
  console.error(`\n✖ ${message}`);
  process.exit(1);
}

function run(command, args, cwd) {
  console.log(`  $ ${[command, ...args].join(' ')}   (${path.relative(ROOT, cwd) || '.'})`);
  const result = spawnSync(command, args, {
    cwd,
    stdio: 'inherit',
    // npm is a .cmd shim on Windows.
    shell: process.platform === 'win32',
  });
  if (result.status !== 0) fail(`Command failed: ${command} ${args.join(' ')}`);
}

function git(args) {
  return spawnSync('git', args, { cwd: ROOT, encoding: 'utf8' });
}

function toTitle(name) {
  return name
    .split('-')
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ');
}

function secret(bytes) {
  return randomBytes(bytes).toString('base64url');
}

function listFiles() {
  const tracked = git(['ls-files', '-z', '--cached', '--others', '--exclude-standard']);
  if (tracked.status === 0) {
    return tracked.stdout.split('\0').filter(Boolean);
  }
  const files = [];
  const walk = (dir) => {
    for (const entry of readdirSync(path.join(ROOT, dir), { withFileTypes: true })) {
      if (SKIP_DIRS.has(entry.name)) continue;
      const rel = dir ? `${dir}/${entry.name}` : entry.name;
      if (entry.isDirectory()) walk(rel);
      else if (entry.isFile()) files.push(rel);
    }
  };
  walk('');
  return files;
}

/**
 * Removes fenced regions. `remove` says which kinds lose their content; for the
 * other kinds only the marker lines go. Throws on unbalanced markers.
 */
function stripRegions(text, remove, file = '<text>') {
  const lines = text.split('\n');
  const out = [];
  let open = null; // { kind, line }
  lines.forEach((line, index) => {
    const match = MARKER.exec(line);
    if (!match) {
      if (!open || !remove.has(open.kind)) out.push(line);
      return;
    }
    const [, kind, edge] = match;
    if (edge === 'start') {
      if (open) throw new Error(`${file}:${index + 1}: template-${kind}:start inside an open template-${open.kind} region (line ${open.line})`);
      open = { kind, line: index + 1 };
    } else {
      if (!open || open.kind !== kind) throw new Error(`${file}:${index + 1}: template-${kind}:end without a matching start`);
      open = null;
    }
  });
  if (open) throw new Error(`${file}:${open.line}: template-${open.kind}:start is never closed`);
  const result = out.join('\n');
  // A removed region leaves the blank lines that surrounded it: keep one.
  return out.length === lines.length ? result : result.replace(/\n{3,}/g, '\n\n');
}

async function confirm(question) {
  if (!process.stdin.isTTY) fail('Not an interactive terminal: pass --yes to confirm.');
  const rl = createInterface({ input: process.stdin, output: process.stdout });
  const answer = await rl.question(`${question} [y/N] `);
  rl.close();
  return /^y(es)?$/i.test(answer.trim());
}

async function main() {
  let options;
  try {
    ({ values: options } = parseArgs({
      options: {
        name: { type: 'string' },
        title: { type: 'string' },
        'remove-example': { type: 'boolean', default: false },
        'skip-install': { type: 'boolean', default: false },
        yes: { type: 'boolean', default: false },
        force: { type: 'boolean', default: false },
        help: { type: 'boolean', default: false },
      },
    }));
  } catch (error) {
    fail(`${error.message}\n\n${USAGE}`);
  }
  if (options.help) {
    console.log(USAGE);
    return;
  }

  const name = options.name ?? '';
  if (!/^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/.test(name) || name.length > 40) {
    fail(`--name must be kebab-case, 1-40 characters (e.g. my-shop).\n\n${USAGE}`);
  }
  const title = (options.title ?? toTitle(name)).trim();
  if (!title || /[\r\n"`$\\<>]/.test(title) || title.length > 60) {
    fail('--title must be 1-60 characters without quotes, backticks, $, \\ or < >.');
  }
  const snake = name.replaceAll('-', '_');
  const removeExample = options['remove-example'];
  const install = !options['skip-install'];

  const [major] = process.versions.node.split('.').map(Number);
  if (major < 24) fail(`Node 24 or newer is required (found ${process.versions.node}).`);

  const status = git(['status', '--porcelain']);
  if (status.status !== 0 && !options.force) {
    fail('Not a git repository, so the changes could not be undone. Run `git init && git add -A && git commit -m "chore: template"` first, or pass --force.');
  }
  if (status.status === 0 && status.stdout.trim() !== '' && !options.force) {
    fail('The git working tree has uncommitted changes. Commit or stash them first (or pass --force).');
  }
  if (spawnSync('go', ['version'], { shell: process.platform === 'win32' }).status !== 0) {
    fail('Go is required (see backend/go.mod for the version): https://go.dev/dl/');
  }
  if (removeExample && !install && !existsSync(path.join(ROOT, 'frontend', 'node_modules'))) {
    fail('--remove-example regenerates the API types, which needs frontend/node_modules. Drop --skip-install.');
  }

  console.log(`
This will:
  • rename the project to "${name}" (title "${title}", database ${snake})
  • write backend/.env and .env with new random secrets (existing files are kept)
  • remove template-only parts, including this script
${removeExample ? '  • remove the sample "Berita" domain (API, tables, UI, tests)\n' : ''}${install ? '  • run npm install in . and frontend/, go mod tidy in backend/, then refresh generated files\n' : ''}`);
  if (!options.yes && !(await confirm('Continue?'))) fail('Cancelled.');

  // 1. Remove the example's own files.
  if (removeExample) {
    for (const rel of EXAMPLE_PATHS) rmSync(path.join(ROOT, rel), { recursive: true, force: true });
  }

  // 2. Strip fenced regions and rename, in every text file of the project.
  const removeKinds = new Set(removeExample ? ['only', 'example'] : ['only']);
  const renames = [
    ['react-golang', name],
    ['react_golang', snake],
    ['React Golang', title],
    ['wartakaca.id', 'example.com'],
    ['WartaKaca', title],
  ];
  let changed = 0;
  for (const rel of listFiles()) {
    if (rel === SELF || BINARY_EXT.test(rel)) continue;
    const file = path.join(ROOT, rel);
    if (!existsSync(file) || !statSync(file).isFile()) continue;
    const original = readFileSync(file, 'utf8');
    if (original.includes('\0')) continue;
    let text = stripRegions(original, removeKinds, rel);
    for (const [from, to] of renames) text = text.replaceAll(from, to);
    if (rel === 'README.md') text = text.replace(/^# .*$/m, `# ${title}`);
    if (rel === 'frontend/index.html') text = text.replace(/<title>.*<\/title>/, `<title>${title}</title>`);
    if (text !== original) {
      writeFileSync(file, text);
      changed += 1;
    }
  }
  console.log(`✔ Updated ${changed} files`);

  // 3. Fresh secrets. .env files are git-ignored and never overwritten.
  const backendEnv = path.join(ROOT, 'backend', '.env');
  if (existsSync(backendEnv)) {
    console.log('• backend/.env exists, left unchanged');
  } else {
    const example = readFileSync(path.join(ROOT, 'backend', '.env.example'), 'utf8');
    writeFileSync(backendEnv, example.replace(/^JWT_SECRET=.*$/m, `JWT_SECRET="${secret(48)}"`));
    console.log('✔ Wrote backend/.env (random JWT_SECRET)');
  }
  const composeEnv = path.join(ROOT, '.env');
  if (existsSync(composeEnv)) {
    console.log('• .env exists, left unchanged');
  } else {
    writeFileSync(
      composeEnv,
      [
        '# Secrets for `docker compose --profile full` (git-ignored, never commit).',
        `JWT_SECRET=${secret(48)}`,
        `METRICS_TOKEN=${secret(32)}`,
        `GRAFANA_ADMIN_PASSWORD=${secret(18)}`,
        '',
      ].join('\n'),
    );
    console.log('✔ Wrote .env (JWT_SECRET, METRICS_TOKEN, GRAFANA_ADMIN_PASSWORD)');
  }

  // 4. Go code: removed regions can leave import groups unformatted.
  const backend = path.join(ROOT, 'backend');
  const frontend = path.join(ROOT, 'frontend');
  run('gofmt', ['-w', '.'], backend);

  // 5. Dependencies (go mod tidy drops modules only the example used).
  if (install) {
    for (const dir of [ROOT, frontend]) run('npm', ['install', '--no-audit', '--no-fund'], dir);
    run('go', ['mod', 'tidy'], backend);
  }

  // 6. The API contract and the frontend types generated from it.
  run('go', ['run', './cmd/openapi'], backend);
  if (install || removeExample) run('npm', ['run', 'api:types'], frontend);

  // 7. This script is template-only too.
  rmSync(path.join(ROOT, SELF));
  const scriptsDir = path.dirname(path.join(ROOT, SELF));
  if (readdirSync(scriptsDir).length === 0) rmSync(scriptsDir, { recursive: true });

  console.log(`
✔ ${title} is ready. Next:
  git diff                      # review, then commit
  docker compose up -d          # Postgres, Redis, Mailpit
  cd backend && go run ./cmd/migrate && go run ./cmd/seed && go run ./cmd/api
  cd frontend && npm run dev    # http://localhost:5173
`);
}

await main();
