import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from '../../../.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(__dirname, '../../..');
const control = path.join(repo, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');
const outDir = __dirname;
const defaultViewport = { width: 1280, height: 900 };

function run(cmd, args, opts = {}) {
    const result = spawnSync(cmd, args, {
        cwd: opts.cwd ?? repo,
        env: { ...process.env, ...opts.env },
        encoding: 'utf8',
    });
    if (result.status !== 0 && !opts.allowFail) {
        throw new Error(`${cmd} ${args.join(' ')} failed:\n${result.stderr}\n${result.stdout}`);
    }
    return result.stdout;
}

function parseLaunch(stdout) {
    const map = Object.fromEntries(
        stdout
            .split('\n')
            .map((line) => line.split('='))
            .filter((pair) => pair.length === 2),
    );
    if (!map.URL || !map.OD_VERIFY_HOME) {
        throw new Error(`launch output missing URL or OD_VERIFY_HOME:\n${stdout}`);
    }
    return { url: map.URL.trim(), home: map.OD_VERIFY_HOME.trim() };
}

function appKeyFromPid(pid) {
    const raw = fs.readFileSync(`/proc/${pid}/environ`);
    const entry = raw
        .toString('utf8')
        .split('\0')
        .find((line) => line.startsWith('APP_KEY='));
    if (!entry) {
        throw new Error(`APP_KEY not found in /proc/${pid}/environ`);
    }
    return entry.slice('APP_KEY='.length);
}

function readVerifyState(home) {
    return JSON.parse(fs.readFileSync(path.join(home, 'state.json'), 'utf8'));
}

function parseS2Ids(stdout) {
    const ids = {};
    const keys =
        'aligned|not_aligned|strict_not_aligned|unknown|no_dkim_details|no_dkim_key|dkim_failed_only|dkim_failed_and_good|dmarc_lookup_failed';
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(new RegExp(`^(${keys})=(\\d+)`));
        if (match) ids[match[1]] = Number(match[2]);
    }
    for (const key of keys.split('|')) {
        if (!ids[key]) {
            throw new Error(`dev:auth-alignment-s2-demo missing ${key}:\n${stdout}`);
        }
    }
    return ids;
}

function parseS1Ids(stdout) {
    const ids = {};
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(/^(mixed|provisional|issues)=(\d+)/);
        if (match) ids[match[1]] = Number(match[2]);
    }
    if (!ids.mixed || !ids.provisional || !ids.issues) {
        throw new Error(`dev:placement-s1-demo did not print ids:\n${stdout}`);
    }
    return ids;
}

async function login(page, baseUrl) {
    await page.goto(`${baseUrl}/login`, { waitUntil: 'networkidle' });
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL('**/dashboard');
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
}

async function resetViewport(page) {
    await page.setViewportSize(defaultViewport);
}

async function shotAlignmentPage(page, baseUrl, testId, file) {
    await resetViewport(page);
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    const section = page.locator('section').filter({ hasText: 'SPF and DKIM alignment with From' }).first();
    await section.waitFor();
    await section.screenshot({ path: path.join(outDir, file) });
}

async function shotMxArticle(page, file) {
    await resetViewport(page);
    const article = page.locator('article').filter({ hasText: 'Received at the seed MX' }).first();
    await article.waitFor();
    await article.screenshot({ path: path.join(outDir, file) });
}

async function captureBeforeOnS1Base() {
    const worktree = path.join(os.tmpdir(), 'open-deliverability-s2-before');
    run('git', ['worktree', 'remove', '--force', worktree], { cwd: repo, allowFail: true });
    run('git', ['worktree', 'add', '--detach', worktree, 'origin/cursor/seed-placement-rates-s1-7e22'], {
        cwd: repo,
    });
    try {
        if (!fs.existsSync(path.join(worktree, 'public/build/manifest.json'))) {
            run('pnpm', ['run', 'build'], { cwd: worktree });
        }
        const wtControl = path.join(
            worktree,
            '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability',
        );
        run(wtControl, ['cleanup'], { cwd: worktree });
        const launch = parseLaunch(run(wtControl, ['launch'], { cwd: worktree }));
        const state = readVerifyState(launch.home);
        const appKey = appKeyFromPid(state.pid);
        const seedEnv = {
            APP_ENV: 'local',
            APP_KEY: appKey,
            DATABASE_URL: `sqlite:${launch.home}/database.sqlite`,
        };
        const ids = parseS1Ids(run('go', ['run', '.', 'dev:placement-s1-demo'], { cwd: worktree, env: seedEnv }));
        const browser = await chromium.launch({ headless: true });
        const page = await browser.newPage();
        await page.setViewportSize(defaultViewport);
        await login(page, launch.url);
        await page.goto(`${launch.url}/seed-tests/${ids.mixed}`, { waitUntil: 'networkidle' });
        await page.getByRole('heading', { name: 'Received at the seed MX' }).waitFor();
        await shotMxArticle(page, 'before.png');
        await browser.close();
        run(wtControl, ['cleanup'], { cwd: worktree });
    } finally {
        run('git', ['worktree', 'remove', '--force', worktree], { cwd: repo, allowFail: true });
    }
}

run(control, ['cleanup'], {});
run('pnpm', ['run', 'build'], {});
const launch = parseLaunch(run(control, ['launch'], {}));
const state = readVerifyState(launch.home);
const appKey = appKeyFromPid(state.pid);
const seedEnv = {
    APP_ENV: 'local',
    APP_KEY: appKey,
    DATABASE_URL: `sqlite:${launch.home}/database.sqlite`,
};
const s2Ids = parseS2Ids(run('go', ['run', '.', 'dev:auth-alignment-s2-demo'], { env: seedEnv }));
const s1Ids = parseS1Ids(run('go', ['run', '.', 'dev:placement-s1-demo'], { env: seedEnv }));

async function shotViewport(page, file, width, height = 1200) {
    await page.setViewportSize({ width, height });
    await page.screenshot({ path: path.join(outDir, file), fullPage: true });
}

async function shotSection(page, selector, file, fullPage = false) {
    await resetViewport(page);
    const section = page.locator(selector).first();
    await section.waitFor();
    if (fullPage) {
        await page.screenshot({ path: path.join(outDir, file), fullPage: true });
    } else {
        await section.screenshot({ path: path.join(outDir, file) });
    }
}

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
await page.setViewportSize(defaultViewport);
await login(page, launch.url);

await page.goto(`${launch.url}/dashboard`, { waitUntil: 'networkidle' });
await page.getByRole('link', { name: 'S1 demo — provisional' }).waitFor({ timeout: 30_000 });
await shotViewport(page, 'dashboard-1440-provisional.png', 1440, 1400);
await shotViewport(page, 'dashboard-390-provisional.png', 390, 1600);

await resetViewport(page);
await page.goto(`${launch.url}/seed-tests/${s1Ids.mixed}`, { waitUntil: 'networkidle' });
await shotSection(page, 'section:has-text("Placement by provider")', 'seed-show-provider-table.png', true);
await shotSection(page, 'section:has-text("Placement overall")', 'seed-show-gmail-tab-rows.png');

await page.goto(`${launch.url}/seed-tests/${s1Ids.issues}`, { waitUntil: 'networkidle' });
await page.getByText('Folder label not in the usual set.').waitFor({ timeout: 30_000 });
await shotSection(page, 'section:has-text("Placement overall")', 'seed-show-unrecognized.png');

const alignmentShots = [
    ['aligned', 'aligned.png'],
    ['not_aligned', 'not-aligned.png'],
    ['strict_not_aligned', 'strict-not-aligned.png'],
    ['unknown', 'unknown.png'],
    ['no_dkim_details', 'no-dkim-details.png'],
    ['no_dkim_key', 'no-dkim-key.png'],
    ['dkim_failed_only', 'dkim-failed-only.png'],
    ['dkim_failed_and_good', 'dkim-failed-and-good.png'],
    ['dmarc_lookup_failed', 'dmarc-lookup-failed.png'],
];
for (const [key, file] of alignmentShots) {
    await shotAlignmentPage(page, launch.url, s2Ids[key], file);
}

await browser.close();
run(control, ['cleanup'], {});

await captureBeforeOnS1Base();

console.log('Screenshots written to', outDir);
