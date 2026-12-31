import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from '../../../.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(__dirname, '../../..');
const control = path.join(repo, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');
const outDir = __dirname;

function run(cmd, args, env = {}) {
    const result = spawnSync(cmd, args, {
        cwd: repo,
        env: { ...process.env, ...env },
        encoding: 'utf8',
    });
    if (result.status !== 0) {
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

function parseIds(stdout) {
    const ids = {};
    for (const line of stdout.split('\n')) {
        const match = line.trim().match(/^(mixed|provisional|empty|issues)=(\d+)/);
        if (match) ids[match[1]] = Number(match[2]);
    }
    if (!ids.mixed || !ids.provisional || !ids.empty || !ids.issues) {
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

async function shot(page, file, width, height = 900) {
    await page.setViewportSize({ width, height });
    await page.evaluate(() => {
        document.documentElement.style.height = 'auto';
        document.body.style.height = 'auto';
        for (const el of document.querySelectorAll('*')) {
            const style = getComputedStyle(el);
            if (style.overflowY === 'auto' || style.overflowY === 'scroll') {
                el.style.overflow = 'visible';
                el.style.maxHeight = 'none';
            }
        }
    });
    await page.screenshot({ path: path.join(outDir, file), fullPage: true });
}

run(control, ['cleanup'], {});
const launch = parseLaunch(run(control, ['launch'], {}));
const state = readVerifyState(launch.home);
const appKey = appKeyFromPid(state.pid);
const database = `sqlite:${launch.home}/database.sqlite`;
const seedEnv = {
    APP_ENV: 'local',
    APP_KEY: appKey,
    DATABASE_URL: database,
};
const ids = parseIds(run('go', ['run', '.', 'dev:placement-s1-demo'], seedEnv));

const browser = await chromium.launch({ headless: true });
const context = await browser.newContext();
const page = await context.newPage();

await login(page, launch.url);
await page.goto(`${launch.url}/dashboard`, { waitUntil: 'networkidle' });
await shot(page, 'after-dashboard-1440.png', 1440, 1000);
await shot(page, 'after-dashboard-390.png', 390, 1200);
await page.goto(`${launch.url}/seed-tests/${ids.mixed}`, { waitUntil: 'networkidle' });
await shot(page, 'after-seed-show.png', 1440, 1400);
await page.goto(`${launch.url}/seed-tests/${ids.provisional}`, { waitUntil: 'networkidle' });
await shot(page, 'after-seed-show-provisional.png', 1440, 1000);
await page.goto(`${launch.url}/seed-tests/${ids.empty}`, { waitUntil: 'networkidle' });
await shot(page, 'after-seed-show-empty.png', 1440, 800);
await page.goto(`${launch.url}/seed-tests/${ids.issues}`, { waitUntil: 'networkidle' });
await shot(page, 'after-seed-show-error-missing.png', 1440, 1000);

await browser.close();
run(control, ['cleanup'], {});
console.log('Screenshots written to', outDir);
