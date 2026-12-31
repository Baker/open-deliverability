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
const s2Base = '4a40efa8c04ca631a0623ddf1a847a5acf66412e';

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

function parseS3Ids(stdout) {
    const ids = {};
    const keys = 'html_only|mixed|legacy|truncated|no_links';
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(new RegExp(`^(${keys})=(\\d+)`));
        if (match) ids[match[1]] = Number(match[2]);
    }
    for (const key of keys.split('|')) {
        if (!ids[key]) {
            throw new Error(`dev:link-hosts-s3-demo did not print ${key}:\n${stdout}`);
        }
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

async function shotSeedTestPage(page, baseUrl, testId, file, { width = 1280, height = 900, fullPage = true } = {}) {
    await page.setViewportSize({ width, height });
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    await page.locator('section').filter({ hasText: 'Link hosts' }).first().waitFor();
    await page.screenshot({ path: path.join(outDir, file), fullPage });
}

async function captureBeforeOnS2Base() {
    const worktree = path.join(os.tmpdir(), 'open-deliverability-s3-before');
    run('git', ['worktree', 'remove', '--force', worktree], { cwd: repo, allowFail: true });
    run('git', ['worktree', 'add', '--detach', worktree, s2Base], { cwd: repo });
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
        const stdout = run('go', ['run', '.', 'dev:auth-alignment-s2-demo'], { cwd: worktree, env: seedEnv });
        const aligned = Number(stdout.match(/aligned=(\d+)/)?.[1]);
        const browser = await chromium.launch({ headless: true });
        const page = await browser.newPage();
        await resetViewport(page);
        await login(page, launch.url);
        await page.goto(`${launch.url}/seed-tests/${aligned}`, { waitUntil: 'networkidle' });
        await page.getByRole('heading', { name: 'Received at the seed MX' }).waitFor();
        const article = page.locator('article').filter({ hasText: 'Received at the seed MX' }).first();
        await article.screenshot({ path: path.join(outDir, 'before.png') });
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
const ids = parseS3Ids(run('go', ['run', '.', 'dev:link-hosts-s3-demo'], { env: seedEnv }));
const s2Stdout = run('go', ['run', '.', 'dev:auth-alignment-s2-demo'], { env: seedEnv });

function parseDemoId(stdout, key) {
    const match = stdout.match(new RegExp(`^\\s*${key}=(\\d+)`, 'm'));
    if (!match) {
        throw new Error(`demo output missing ${key}:\n${stdout}`);
    }
    return Number(match[1]);
}

async function shotAlignmentSection(page, baseUrl, testId, file) {
    await page.setViewportSize(defaultViewport);
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    const section = page.locator('section').filter({ hasText: 'SPF and DKIM alignment with From' }).first();
    await section.waitFor();
    await section.screenshot({ path: path.join(outDir, file) });
}

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();

await login(page, launch.url);

for (const [key, file, height] of [
    ['html_only', 'html-only.png', 900],
    ['mixed', 'mixed-org-third-party.png', 1400],
    ['legacy', 'legacy-not-recorded.png', 900],
    ['no_links', 'no-links-found.png', 900],
    ['truncated', 'truncated-over-50.png', 3600],
]) {
    await shotSeedTestPage(page, launch.url, ids[key], file, { width: 1280, height, fullPage: true });
}
async function shotLinkHostsPanel(browser, baseUrl, testId, file, { width, height }) {
    const context = await browser.newContext({
        viewport: { width, height },
        deviceScaleFactor: 1,
    });
    const narrowPage = await context.newPage();
    try {
        await login(narrowPage, baseUrl);
        await narrowPage.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
        const section = narrowPage.locator('section').filter({ hasText: 'Link hosts' }).first();
        await section.scrollIntoViewIfNeeded();
        await section.waitFor();
        const box = await section.boundingBox();
        if (!box) {
            throw new Error('Link hosts section has no layout box');
        }
        const clipY = Math.max(0, Math.floor(box.y - 12));
        const clipHeight = Math.min(Math.ceil(box.height + 24), height - clipY);
        await narrowPage.screenshot({
            path: path.join(outDir, file),
            clip: { x: 0, y: clipY, width, height: clipHeight },
        });
    } finally {
        await context.close();
    }
}

await shotLinkHostsPanel(browser, launch.url, ids.mixed, 'link-hosts-390.png', {
    width: 390,
    height: 1400,
});
for (const [key, file] of [
    ['dkim_failed_only', 'alignment-dkim-failed-from-header.png'],
    ['dmarc_unrecognized_alignment', 'alignment-dmarc-unrecognized.png'],
    ['from_idn', 'alignment-from-idn.png'],
]) {
    await shotAlignmentSection(page, launch.url, parseDemoId(s2Stdout, key), file);
}
await browser.close();
run(control, ['cleanup'], {});

await captureBeforeOnS2Base();
console.log('Screenshots written to', outDir);
