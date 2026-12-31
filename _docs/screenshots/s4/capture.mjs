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

/** App shell uses overflow-y-auto; expand it so `main` + footer paint at full height, then capture `main`. */
async function prepareFullMainCapture(page) {
    await page.evaluate(() => {
        for (const scrollEl of document.querySelectorAll('div.flex-1.overflow-y-auto')) {
            if (scrollEl instanceof HTMLElement) {
                scrollEl.style.overflow = 'visible';
                scrollEl.style.height = 'auto';
                scrollEl.style.maxHeight = 'none';
            }
        }
        for (const shell of document.querySelectorAll('.h-dvh')) {
            if (shell instanceof HTMLElement) {
                shell.style.height = 'auto';
                shell.style.minHeight = '0';
            }
        }
    });
}

async function shotSeedTest(page, baseUrl, testId, file, width, wait) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    if (typeof wait === 'string') {
        await page.getByText(wait, { exact: false }).first().waitFor({ timeout: 30_000 });
    } else if (wait?.locator) {
        await wait.locator.waitFor({ timeout: 30_000 });
    }
    const main = page.locator('main');
    await prepareFullMainCapture(page);
    const box = await main.boundingBox();
    if (!box || box.height < 400) {
        throw new Error(`seed-tests/${testId}: main bounding box too small (${JSON.stringify(box)})`);
    }
    const viewportHeight = Math.min(Math.ceil(box.height) + 80, 16384);
    await page.setViewportSize({ width, height: viewportHeight });
    await prepareFullMainCapture(page);
    await main.screenshot({ path: path.join(outDir, file) });
}

function pngSize(file) {
    const buf = fs.readFileSync(path.join(outDir, file));
    if (buf.readUInt32BE(0) !== 0x89504e47) {
        throw new Error(`${file}: not a PNG`);
    }
    return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}

function assertShot(file, { minHeight, mustContainText }) {
    const { width, height } = pngSize(file);
    if (minHeight && height < minHeight) {
        throw new Error(`${file}: height ${height}px < min ${minHeight}px (likely viewport crop)`);
    }
    console.log(`  ok ${file} ${width}x${height}`);
    return { width, height, mustContainText };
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

const blocklists = () => page.locator('section').filter({ hasText: 'Link blocklists' }).first();
const receivedMx = () => page.getByRole('heading', { name: 'Received at the seed MX' });

for (const [key, file] of [
    ['before', 'before.png'],
    ['listed', 'listed.png'],
    ['clean', 'clean.png'],
    ['incomplete', 'incomplete.png'],
    ['error', 'scan-error.png'],
    ['no_links', 'no-links.png'],
    ['pending', 'pending.png'],
]) {
    const wait =
        key === 'before'
            ? { locator: receivedMx() }
            : key === 'pending'
                ? 'Checking extracted link hosts against domain and IP blocklists'
              : { locator: blocklists() };
    await shotSeedTest(page, launch.url, ids[key], file, 1280, wait);
}

await shotSeedTest(page, launch.url, ids.listed, 'listed-mobile.png', 390, {
    locator: blocklists(),
});

for (const [key, file, wait] of [
    ['dmarc_invalid', 'followup-dmarc-invalid.png', 'DMARC record is invalid, alignment mode unknown'],
    [
        'dmarc_lookup_failed',
        'followup-dmarc-lookup-failed.png',
        'DMARC lookup failed, alignment mode unknown',
    ],
    ['idn_summary', 'followup-idn-summary.png', 'xn--bcher-kva.example'],
]) {
    await shotSeedTest(page, launch.url, ids[key], file, 1280, wait);
}

await shotSeedTest(page, launch.url, ids.idn_summary, 'followup-idn-summary-mobile.png', 390, 'xn--bcher-kva.example');

await browser.close();
run(control, ['cleanup'], {});

console.log('Screenshot checks:');
assertShot('listed.png', { minHeight: 1000 });
assertShot('listed-mobile.png', { minHeight: 1000 });
assertShot('clean.png', { minHeight: 1000 });
assertShot('incomplete.png', { minHeight: 1000 });
assertShot('scan-error.png', { minHeight: 1000 });
assertShot('followup-dmarc-invalid.png', { minHeight: 1000 });
assertShot('followup-dmarc-lookup-failed.png', { minHeight: 1000 });
assertShot('followup-idn-summary.png', { minHeight: 1000 });
assertShot('followup-idn-summary-mobile.png', { minHeight: 1000 });

console.log('Screenshots written to', outDir);