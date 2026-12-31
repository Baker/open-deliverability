#!/usr/bin/env node
/**
 * Capture M4 PR screenshots against the isolated verify server.
 * Prereq: `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability launch`
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';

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

const states = [
    {
        file: 'before',
        ip: { kind: 'ipv4', address: '198.18.0.10', label: 'M4 before' },
        row: null,
    },
    {
        file: 'forward-confirmed',
        ip: { kind: 'ipv4', address: '198.18.0.11', label: 'M4 confirmed' },
        row: {
            status: 'forward_confirmed',
            names: ['mail.example.com'],
            confirmed: 'mail.example.com',
            forwards: [{ name: 'mail.example.com', addrs: ['198.18.0.11'] }],
            address: '198.18.0.11',
        },
    },
    {
        file: 'missing',
        ip: { kind: 'ipv4', address: '198.18.0.12', label: 'M4 missing' },
        row: { status: 'missing', address: '198.18.0.12' },
    },
    {
        file: 'mismatch',
        ip: { kind: 'ipv4', address: '198.18.0.13', label: 'M4 mismatch' },
        row: {
            status: 'mismatch',
            names: ['mail.example.com'],
            forwards: [{ name: 'mail.example.com', addrs: ['198.18.0.99'] }],
            address: '198.18.0.13',
        },
    },
    {
        file: 'error',
        ip: { kind: 'ipv4', address: '198.18.0.14', label: 'M4 error' },
        row: { status: 'error', error: 'DNS lookup timed out', address: '198.18.0.14' },
    },
    {
        file: 'partial-truncated',
        ip: { kind: 'ipv4', address: '198.18.0.15', label: 'M4 partial' },
        row: {
            status: 'error',
            error: 'Only the first 10 PTR names were checked',
            truncated: true,
            names: Array.from({ length: 12 }, (_, i) => `ptr${i}.example.com`),
            forwards: Array.from({ length: 10 }, (_, i) => ({
                name: `ptr${i}.example.com`,
                addrs: ['198.18.0.99'],
            })),
            address: '198.18.0.15',
        },
    },
    {
        file: 'skipped-private',
        ip: { kind: 'ipv4', address: '10.0.0.5', label: 'M4 private' },
        row: { status: 'skipped', skip_kind: 'private', address: '10.0.0.5' },
    },
    {
        file: 'forward-confirmed-ipv6',
        ip: { kind: 'ipv6', address: '2606:4700::11', label: 'M4 v6 confirmed' },
        row: {
            status: 'forward_confirmed',
            names: ['v6.example.com'],
            confirmed: 'v6.example.com',
            forwards: [{ name: 'v6.example.com', addrs: ['2606:4700::11'] }],
            address: '2606:4700::11',
        },
    },
    {
        file: 'missing-ipv6',
        ip: { kind: 'ipv6', address: '2606:4700::12', label: 'M4 v6 missing' },
        row: { status: 'missing', address: '2606:4700::12' },
    },
    {
        file: 'mismatch-ipv6',
        ip: { kind: 'ipv6', address: '2606:4700::13', label: 'M4 v6 mismatch' },
        row: {
            status: 'mismatch',
            names: ['v6.example.com'],
            forwards: [{ name: 'v6.example.com', addrs: ['2606:4700::99'] }],
            address: '2606:4700::13',
        },
    },
    {
        file: 'error-ipv6',
        ip: { kind: 'ipv6', address: '2606:4700::14', label: 'M4 v6 error' },
        row: { status: 'error', error: 'DNS lookup failed', address: '2606:4700::14' },
    },
    {
        file: 'skipped-loopback-ipv6',
        ip: { kind: 'ipv6', address: '::1', label: 'M4 loopback' },
        row: { status: 'skipped', skip_kind: 'loopback', address: '::1' },
    },
];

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
    const { spawnSync } = await import('node:child_process');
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

async function shot(page, baseUrl, ipId, outPath) {
    await page.goto(`${baseUrl}/monitored-ips/${ipId}`);
    await page.getByRole('heading', { name: 'Reverse DNS' }).waitFor();
    await page.screenshot({ path: outPath, fullPage: true });
}

async function main() {
    const latest = readLatest();
    const dbPath = latest.database;
    const baseUrl = latest.url;
    fs.mkdirSync(outDir, { recursive: true });

    const browser = await chromium.launch({ headless: true });
    try {
        for (const width of [1280, 390]) {
            const suffix = width === 390 ? '-mobile-390' : '-desktop';
            const context = await browser.newContext({
                viewport: { width, height: width === 390 ? 844 : 800 },
            });
            const page = await context.newPage();
            await login(page, baseUrl);

            if (width === 1280) {
                await page.goto(`${baseUrl}/monitored-ips`);
                await page.screenshot({
                    path: path.join(outDir, `before-parent${suffix}.png`),
                    fullPage: true,
                });
            }

            for (const state of states) {
                const ipId = await ensureIp(dbPath, state.ip);
                await seedRow(dbPath, ipId, state.row);
                await shot(page, baseUrl, ipId, path.join(outDir, `${state.file}${suffix}.png`));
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
