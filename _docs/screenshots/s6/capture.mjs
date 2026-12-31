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

const viewports = [
    { suffix: '1280', width: 1280, height: 900 },
    { suffix: '390', width: 390, height: 844 },
];

const s6Keys =
    'pass|absent|malformed|mailto_only|http_only|no_one_click|dkim_headers_unknown|dkim_unsigned|dkim_no_passing|dkim_split|header_cap|clipped_value|not_recorded';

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

function parseS6Ids(stdout) {
    const ids = {};
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(new RegExp(`^(${s6Keys})=(\\d+)`));
        if (match) ids[match[1]] = Number(match[2]);
    }
    for (const key of s6Keys.split('|')) {
        if (!ids[key]) {
            throw new Error(`dev:unsubscribe-s6-demo missing ${key}:\n${stdout}`);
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
}

async function prepareSeedMxArticle(page, baseUrl, testId) {
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    const article = page
        .locator('article')
        .filter({ has: page.getByRole('heading', { name: 'Received at the seed MX' }) })
        .first();
    await article.waitFor();
    const details = article.locator('details').filter({ hasText: 'Headers' });
    if ((await details.count()) > 0) {
        await details.evaluate((el) => el.setAttribute('open', ''));
    }
}

/** App shell uses h-dvh + overflow-y-auto; expand so Playwright fullPage captures title through footer. */
async function unlockShellForFullPageCapture(page) {
    await page.addStyleTag({
        content: `
            html, body {
                height: auto !important;
                min-height: auto !important;
                overflow: visible !important;
            }
            .h-dvh {
                height: auto !important;
                min-height: 100dvh !important;
            }
            .overflow-y-auto {
                overflow: visible !important;
                height: auto !important;
                max-height: none !important;
            }
            .min-h-0 {
                min-height: auto !important;
            }
        `,
    });
    await page.evaluate(() => {
        window.scrollTo(0, 0);
        for (const el of document.querySelectorAll('*')) {
            if (el.scrollTop > 0) el.scrollTop = 0;
        }
    });
}

async function shotFullPage(page, baseName) {
    for (const vp of viewports) {
        await page.setViewportSize({ width: vp.width, height: vp.height });
        await unlockShellForFullPageCapture(page);
        const docHeight = await page.evaluate(() => document.documentElement.scrollHeight);
        const outPath = path.join(outDir, `${baseName}-${vp.suffix}.png`);
        await page.screenshot({ path: outPath, fullPage: true });
        const height = spawnSync('file', ['-b', outPath], { encoding: 'utf8' }).stdout.trim();
        const match = height.match(/(\d+) x (\d+)/);
        const imageHeight = match ? Number(match[2]) : 0;
        if (docHeight > vp.height && imageHeight <= vp.height) {
            throw new Error(
                `${outPath} is ${imageHeight}px tall but document is ${docHeight}px; layout still clipped`,
            );
        }
    }
}

function parseS2AlignedId(stdout) {
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(/^aligned=(\d+)/);
        if (match) return Number(match[1]);
    }
    throw new Error(`dev:auth-alignment-s2-demo missing aligned=:\n${stdout}`);
}

async function captureBeforeOnBaseBranch() {
    const worktree = path.join(os.tmpdir(), 'open-deliverability-s6-before');
    run('git', ['worktree', 'remove', '--force', worktree], { cwd: repo, allowFail: true });
    run('git', ['worktree', 'add', '--detach', worktree, 'origin/cursor/spf-dkim-alignment-s2-a155'], { cwd: repo });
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
        const s2stdout = run('go', ['run', '.', 'dev:auth-alignment-s2-demo'], { cwd: worktree, env: seedEnv });
        const alignedId = parseS2AlignedId(s2stdout);
        const browser = await chromium.launch({ headless: true });
        const page = await browser.newPage();
        await login(page, launch.url);
        await page.goto(`${launch.url}/seed-tests/${alignedId}`, { waitUntil: 'networkidle' });
        for (const vp of viewports) {
            await page.setViewportSize({ width: vp.width, height: vp.height });
            await unlockShellForFullPageCapture(page);
            const docHeight = await page.evaluate(() => document.documentElement.scrollHeight);
            const outPath = path.join(outDir, `before-${vp.suffix}.png`);
            await page.screenshot({ path: outPath, fullPage: true });
            const height = spawnSync('file', ['-b', outPath], { encoding: 'utf8' }).stdout.trim();
            const match = height.match(/(\d+) x (\d+)/);
            const imageHeight = match ? Number(match[2]) : 0;
            if (docHeight > vp.height && imageHeight <= vp.height) {
                throw new Error(`${outPath} is ${imageHeight}px but document is ${docHeight}px`);
            }
        }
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
const s6Ids = parseS6Ids(run('go', ['run', '.', 'dev:unsubscribe-s6-demo'], { env: seedEnv }));

const shots = [
    ['pass', 'pass'],
    ['absent', 'absent'],
    ['malformed', 'malformed'],
    ['mailto_only', 'mailto-only'],
    ['http_only', 'http-only'],
    ['no_one_click', 'no-one-click'],
    ['dkim_headers_unknown', 'dkim-headers-unknown'],
    ['dkim_unsigned', 'dkim-not-signed'],
    ['dkim_no_passing', 'dkim-no-passing'],
    ['dkim_split', 'dkim-split'],
    ['header_cap', 'header-cap'],
    ['clipped_value', 'clipped-value'],
    ['not_recorded', 'not-recorded'],
];

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
await login(page, launch.url);

for (const [key, file] of shots) {
    await prepareSeedMxArticle(page, launch.url, s6Ids[key]);
    await shotFullPage(page, file);
}

await browser.close();
run(control, ['cleanup'], {});

await captureBeforeOnBaseBranch();

console.log('Screenshots written to', outDir);
