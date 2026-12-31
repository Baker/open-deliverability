import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from '../../../.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(__dirname, '../../..');
const control = path.join(repo, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');
const outDir = __dirname;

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

function parseS4Ids(stdout) {
    const ids = {};
    const keys = 'listed|clean|incomplete|error|no_links|pending|before|dmarc_invalid|dmarc_lookup_failed|idn_summary';
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(new RegExp(`^(${keys})=(\\d+)`));
        if (match) ids[match[1]] = Number(match[2]);
    }
    for (const key of keys.split('|')) {
        if (!ids[key]) {
            throw new Error(`dev:link-blocklist-s4-demo did not print ${key}:\n${stdout}`);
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

async function shotFullPage(page, baseUrl, testId, file, width) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    await page.locator('section').filter({ hasText: 'Link blocklists' }).first().waitFor();
    await page.screenshot({ path: path.join(outDir, file), fullPage: true });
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
run('go', ['run', '.', 'dev:users'], { env: seedEnv });
const ids = parseS4Ids(run('go', ['run', '.', 'dev:link-blocklist-s4-demo'], { env: seedEnv }));

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
await login(page, launch.url);

for (const [key, file] of [
    ['before', 'before.png'],
    ['listed', 'listed.png'],
    ['clean', 'clean.png'],
    ['incomplete', 'incomplete.png'],
    ['error', 'scan-error.png'],
    ['no_links', 'no-links.png'],
]) {
    await shotFullPage(page, launch.url, ids[key], file, 1280);
}
await shotFullPage(page, launch.url, ids.listed, 'listed-mobile.png', 390);
for (const [key, file] of [
    ['dmarc_invalid', 'followup-dmarc-invalid.png'],
    ['dmarc_lookup_failed', 'followup-dmarc-lookup-failed.png'],
    ['idn_summary', 'followup-idn-summary.png'],
]) {
    await shotFullPage(page, launch.url, ids[key], file, 1280);
}
await shotFullPage(page, launch.url, ids.idn_summary, 'followup-idn-summary-mobile.png', 390);
await browser.close();
run(control, ['cleanup'], {});
console.log('Screenshots written to', outDir);
