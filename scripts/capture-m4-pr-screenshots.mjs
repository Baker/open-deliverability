#!/usr/bin/env node
/**
 * Capture M4 PR screenshots against the isolated verify server.
 * Prereq: `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability launch`
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';
import { spawnSync } from 'node:child_process';

const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const require = createRequire(import.meta.url);
const { chromium } = require(
    path.join(
        repo,
        '.cursor/skills/verify-open-deliverability/bin/node_modules/.pnpm/playwright@1.62.0/node_modules/playwright',
    ),
);
const outDir = path.join(repo, '_docs/pr-assets/m4');
const runsRoot = '/tmp/open-deliverability-verify';

function loadScenes() {
    const r = spawnSync('go', ['run', path.join(repo, 'scripts/m4-reverse-dns-seeds.go')], {
        encoding: 'utf8',
        cwd: repo,
    });
    if (r.status !== 0) {
        throw new Error(r.stderr || r.stdout || 'go run m4-reverse-dns-seeds.go failed');
    }
    return JSON.parse(r.stdout);
}

function readLatest() {
    const latestFile = path.join(runsRoot, 'latest');
    if (!fs.existsSync(latestFile)) {
        throw new Error(`missing ${latestFile}; run control-open-deliverability launch first`);
    }
    const home = fs.readFileSync(latestFile, 'utf8').trim();
    const statePath = path.join(home, 'state.json');
    return JSON.parse(fs.readFileSync(statePath, 'utf8'));
}

async function execSql(dbPath, sql) {
    const r = spawnSync('sqlite3', [dbPath, sql], { encoding: 'utf8' });
    if (r.status !== 0) {
        throw new Error(r.stderr || r.stdout || 'sqlite3 failed');
    }
    return (r.stdout || '').trim();
}

async function ensureIp(dbPath, spec) {
    const existing = await execSql(
        dbPath,
        `SELECT id FROM monitored_ips WHERE address='${spec.address.replace(/'/g, "''")}' LIMIT 1;`,
    );
    if (existing) {
        return Number(existing);
    }
    await execSql(
        dbPath,
        `INSERT INTO monitored_ips (team_id, kind, address, label, last_status, created_at, updated_at)
         VALUES (2, '${spec.kind}', '${spec.address.replace(/'/g, "''")}', '${spec.label.replace(/'/g, "''")}', 'unknown', datetime('now'), datetime('now'));`,
    );
    return Number(
        await execSql(
            dbPath,
            `SELECT id FROM monitored_ips WHERE address='${spec.address.replace(/'/g, "''")}' LIMIT 1;`,
        ),
    );
}

async function seedRow(dbPath, ipId, row) {
    await execSql(dbPath, `DELETE FROM ip_reverse_dns WHERE monitored_ip_id=${ipId};`);
    if (!row) {
        return;
    }
    const json = JSON.stringify(row).replace(/'/g, "''");
    await execSql(
        dbPath,
        `INSERT INTO ip_reverse_dns (monitored_ip_id, checked_at, result, created_at, updated_at)
         VALUES (${ipId}, datetime('now'), '${json}', datetime('now'), datetime('now'));`,
    );
}

async function login(page, baseUrl) {
    await page.goto(`${baseUrl}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByRole('textbox', { name: 'Password' }).fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
}

const expects = {
    'never-checked': ['No reverse DNS check yet. Choose Check now to run one.'],
    mismatch: ['does not match this IP'],
    'mismatch-ipv6': ['does not match this IP'],
    'partial-no-match-ipv4': [
        'No match in the first 10 PTR names',
        'Only the first 10 PTR names were checked, and none resolves back to this IP',
        '2 more names were not checked.',
        'The names under "We did not check" might still match this IP',
        'ptr-v4-10.example.com',
        'We did not check',
    ],
    'partial-truncated-confirmed': [
        'Reverse DNS confirmed',
        'We checked the first 10 PTR names',
        'We did not check',
        'resolves to',
    ],
    'partial-no-match-ipv6': [
        'No match in the first 10 PTR names',
        'Only the first 10 PTR names were checked, and none resolves back to this IP',
        '2 more names were not checked.',
        'The names under "We did not check" might still match this IP',
        'ptr-v6-10.example.com',
        'We did not check',
    ],
    'skipped-64ff9b-ipv6': ['Not checked: not a public sending IP', 'reserved address'],
    'skipped-fec0-ipv6': ['Not checked: not a public sending IP', "isn't a public sending IP"],
    'partial-truncated-confirmed-ipv6': [
        'Reverse DNS confirmed',
        'We checked the first 10 PTR names',
        'We did not check',
    ],
    'ipv4-mapped-confirmed': ['Reverse DNS confirmed', '93.184.216.20', 'mail-mapped.example.com'],
    'skipped-ipv4-mapped-private': ['Not checked: not a public sending IP', 'private address'],
    'skipped-ipv4-translated': ['Not checked: not a public sending IP', 'reserved address'],
    'legacy-forward-missing-outcome': ['not recorded', 'Check now to refresh'],
    'root-ptr-mismatch': ['DNS root', 'mailbox providers'],
    'root-ptr-with-confirm': ['Reverse DNS confirmed', 'DNS root', 'mail-root-ok.example.com'],
    'skipped-broadcast': ["broadcast address, which can't send mail"],
    'skipped-private': ['This is a private address.'],
    'skipped-ula-ipv6': ['private address'],
    'forward-confirmed': ['mail-confirmed.example.com', 'HELO/EHLO'],
    'forward-fail-alone': ["Couldn't look up mail-servfail.example.com", 'DNS server failed'],
    'forward-fail-with-confirm': [
        'Reverse DNS confirmed',
        "One or more PTR names couldn't be checked",
        "Couldn't look up mail-bad-fwd.example.com",
        'mail-good-fwd.example.com',
    ],
    'aaaa-only-ipv4': ['has no IPv4 (A) address', 'aaaa-only.example.com'],
    'a-only-ipv6': ['has no IPv6 (AAAA) address', 'a-only.example.com'],
    error: ["We'll retry on the next check"],
    'error-ipv6': ["We'll retry on the next check"],
};

async function shot(page, baseUrl, ipId, outPath, sceneFile, expectHeading) {
    await page.goto(`${baseUrl}/monitored-ips/${ipId}`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: 'Reverse DNS' }).waitFor();
    if (expectHeading) {
        await page.getByRole('heading', { name: expectHeading, level: 1 }).waitFor();
    }
    for (const needle of expects[sceneFile] ?? []) {
        try {
            await page.waitForFunction((n) => document.body.innerText.includes(n), needle, { timeout: 15000 });
        } catch (err) {
            throw new Error(`scene ${sceneFile} missing text ${JSON.stringify(needle)}: ${err.message}`);
        }
    }
    await page.evaluate(() => {
        const el = document.querySelector('.flex-1.overflow-y-auto');
        if (el instanceof HTMLElement) {
            el.style.overflow = 'visible';
            el.style.maxHeight = 'none';
            el.style.height = 'auto';
        }
    });
    await page.screenshot({ path: outPath, fullPage: true });
}

async function main() {
    let scenes = loadScenes();
    const only = process.env.M4_SCENES?.split(',')
        .map((s) => s.trim())
        .filter(Boolean);
    if (only?.length) {
        scenes = scenes.filter((s) => only.includes(s.file));
        if (scenes.length === 0) {
            throw new Error(`M4_SCENES matched no scenes: ${process.env.M4_SCENES}`);
        }
    }
    const latest = readLatest();
    const dbPath = latest.database;
    const baseUrl = latest.url;
    fs.mkdirSync(outDir, { recursive: true });

    const browser = await chromium.launch({ headless: true });
    try {
        for (const width of [1280, 390]) {
            const suffix = width === 390 ? '-mobile-390' : '-desktop';
            const context = await browser.newContext({
                viewport: { width, height: width === 390 ? 2800 : 800 },
            });
            const page = await context.newPage();
            await login(page, baseUrl);

            for (const scene of scenes) {
                const ipId = await ensureIp(dbPath, scene.ip);
                await seedRow(dbPath, ipId, scene.row ?? null);
                const expectHeading = undefined;
                await shot(
                    page,
                    baseUrl,
                    ipId,
                    path.join(outDir, `${scene.file}${suffix}.png`),
                    scene.file,
                    expectHeading,
                );
            }
            await context.close();
        }
    } finally {
        await browser.close();
    }
    process.stdout.write(`wrote screenshots to ${outDir}\n`);
}

main().catch((err) => {
    process.stderr.write(`${err.stack || err}\n`);
    process.exit(1);
});
