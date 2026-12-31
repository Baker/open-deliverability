import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from '../../../.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(__dirname, '../../..');
const control = path.join(repo, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');
const outDir = __dirname;
const s4Base = 'cursor/seed-link-blocklist-s4-8966';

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

function parseS5Ids(stdout) {
    const ids = {};
    const keys =
        'before|confirmed|missing|mismatch|error|skipped|mapped_skip|mapped_pub|unknown|ipv6|partial|singular|translated';
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(new RegExp(`^(${keys})=(\\d+)`));
        if (match) ids[match[1]] = Number(match[2]);
    }
    for (const key of keys.split('|')) {
        if (!ids[key]) {
            throw new Error(`dev:sending-ip-s5-demo did not print ${key}:\n${stdout}`);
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

async function shotSeedTest(page, baseUrl, testId, file, width, wait, { requireSendingIp = true } = {}) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${baseUrl}/seed-tests/${testId}`, { waitUntil: 'networkidle' });
    if (typeof wait === 'string') {
        await page.getByText(wait, { exact: false }).first().waitFor({ timeout: 30_000 });
    } else if (wait?.locator) {
        await wait.locator.waitFor({ timeout: 30_000 });
    }
    if (requireSendingIp) {
        await page.locator('section').filter({ hasText: 'Sending IP' }).first().waitFor({ timeout: 30_000 });
    }
    await prepareFullMainCapture(page);
    await page.screenshot({ path: path.join(outDir, file), fullPage: true });
}

function pngSize(file) {
    const buf = fs.readFileSync(path.join(outDir, file));
    if (buf.readUInt32BE(0) !== 0x89504e47) {
        throw new Error(`${file}: not a PNG`);
    }
    return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}

function assertShot(file, { minHeight, expectWidth }) {
    const { width, height } = pngSize(file);
    if (expectWidth && width !== expectWidth) {
        throw new Error(`${file}: width ${width}px expected ${expectWidth}px`);
    }
    if (minHeight && height < minHeight) {
        throw new Error(`${file}: height ${height}px < min ${minHeight}px (likely viewport crop)`);
    }
    console.log(`  ok ${file} ${width}x${height}`);
}

async function captureBeforeFromS4Base(worktree) {
    run('git', ['fetch', 'origin', s4Base], { cwd: repo });
    run('git', ['worktree', 'add', '--detach', worktree, `origin/${s4Base}`], { cwd: repo });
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
        const stdout = run('go', ['run', '.', 'dev:link-blocklist-s4-demo'], { cwd: worktree, env: seedEnv });
        const beforeId = Number(stdout.match(/before=(\d+)/)?.[1]);
        if (!beforeId) {
            throw new Error(`missing before id:\n${stdout}`);
        }
        const browser = await chromium.launch({ headless: true });
        const page = await browser.newPage();
        await login(page, launch.url);
        const receivedMx = page.getByRole('heading', { name: 'Received at the seed MX' });
        await shotSeedTest(
            page,
            launch.url,
            beforeId,
            'before.png',
            1280,
            { locator: receivedMx },
            {
                requireSendingIp: false,
            },
        );
        await shotSeedTest(
            page,
            launch.url,
            beforeId,
            'before-mobile.png',
            390,
            { locator: receivedMx },
            {
                requireSendingIp: false,
            },
        );
        await browser.close();
        run(wtControl, ['cleanup'], { cwd: worktree });
    } finally {
        run('git', ['worktree', 'remove', '--force', worktree], { cwd: repo, allowFail: true });
    }
}

const worktree = path.join(repo, '.tmp/s5-before-worktree');
await captureBeforeFromS4Base(worktree);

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
const ids = parseS5Ids(run('go', ['run', '.', 'dev:sending-ip-s5-demo'], { env: seedEnv }));

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
await login(page, launch.url);

const shots = [
    ['confirmed', 'confirmed.png', 'Reverse DNS confirmed'],
    ['missing', 'missing.png', 'No reverse DNS (PTR) record'],
    ['mismatch', 'mismatch.png', 'Reverse DNS does not match this IP'],
    ['partial', 'partial-no-match.png', 'No match in the first 10 PTR names'],
    ['singular', 'singular-unchecked-ptr.png', '1 more name was not checked'],
    ['error', 'error.png', "Couldn't check reverse DNS"],
    ['skipped', 'skipped-private.png', 'This is a private address'],
    ['mapped_skip', 'skipped-mapped-private.png', 'This is a private address'],
    ['mapped_pub', 'mapped-public-checked.png', 'Reverse DNS confirmed'],
    ['translated', 'skipped-translated.png', "isn't a public sending IP"],
    ['unknown', 'unknown-ip.png', 'unknown'],
    ['ipv6', 'ipv6.png', '2620:0:862:ed1a::1'],
];

for (const [key, file, wait] of shots) {
    await shotSeedTest(page, launch.url, ids[key], file, 1280, wait);
}

for (const [key, file, wait] of shots) {
    const mobile = file.replace(/\.png$/, '-mobile.png');
    await shotSeedTest(page, launch.url, ids[key], mobile, 390, wait);
}

await browser.close();
run(control, ['cleanup'], {});

console.log('Screenshot checks:');
assertShot('before.png', { minHeight: 800, expectWidth: 1280 });
assertShot('before-mobile.png', { minHeight: 800, expectWidth: 390 });
for (const [, file] of shots) {
    assertShot(file, { minHeight: 800, expectWidth: 1280 });
    const mobile = file.replace(/\.png$/, '-mobile.png');
    assertShot(mobile, { minHeight: 800, expectWidth: 390 });
}
console.log('Screenshots written to', outDir);
