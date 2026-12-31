#!/usr/bin/env node
/**
 * Capture M5b PR screenshots against the isolated verify server.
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
const outDir = path.join(repo, '_docs/pr-assets/m5b');
const runsRoot = '/tmp/open-deliverability-verify';

function loadScenes() {
    const r = spawnSync('go', ['run', path.join(repo, 'scripts/m5b-dns-health-seeds.go')], {
        encoding: 'utf8',
        cwd: repo,
    });
    if (r.status !== 0) {
        throw new Error(r.stderr || r.stdout || 'go run m5b-dns-health-seeds.go failed');
    }
    const jsonStart = r.stdout.indexOf('[');
    return JSON.parse(r.stdout.slice(jsonStart));
}

function readLatest() {
    const latestFile = path.join(runsRoot, 'latest');
    if (!fs.existsSync(latestFile)) {
        throw new Error(`missing ${latestFile}; run control-open-deliverability launch first`);
    }
    const home = fs.readFileSync(latestFile, 'utf8').trim();
    return JSON.parse(fs.readFileSync(path.join(home, 'state.json'), 'utf8'));
}

async function execSql(dbPath, sql) {
    const r = spawnSync('sqlite3', [dbPath, sql], { encoding: 'utf8' });
    if (r.status !== 0) {
        throw new Error(r.stderr || r.stdout || 'sqlite3 failed');
    }
    return (r.stdout || '').trim();
}

async function ensureDomain(dbPath, spec) {
    const esc = (s) => s.replace(/'/g, "''");
    const existing = await execSql(
        dbPath,
        `SELECT id FROM monitored_domains WHERE domain='${esc(spec.domain)}' LIMIT 1;`,
    );
    if (existing) {
        return Number(existing);
    }
    await execSql(
        dbPath,
        `INSERT INTO monitored_domains (team_id, domain, label, last_status, created_at, updated_at)
         VALUES (2, '${esc(spec.domain)}', '${esc(spec.label)}', 'unknown', datetime('now'), datetime('now'));`,
    );
    return Number(
        await execSql(dbPath, `SELECT id FROM monitored_domains WHERE domain='${esc(spec.domain)}' LIMIT 1;`),
    );
}

async function seedHealth(dbPath, domainId, scene) {
    await execSql(dbPath, `DELETE FROM domain_dns_health WHERE monitored_domain_id=${domainId};`);
    if (scene.skip_insert) {
        return;
    }
    const checked = scene.checked_at ? `'${scene.checked_at.replace(/'/g, "''")}'` : "datetime('now')";
    const checks = JSON.stringify(scene.checks).replace(/'/g, "''");
    await execSql(
        dbPath,
        `INSERT INTO domain_dns_health (monitored_domain_id, checked_at, checks, created_at, updated_at)
         VALUES (${domainId}, ${checked}, '${checks}', datetime('now'), datetime('now'));`,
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
    'never-checked': ['The first check runs within 30 minutes, or choose Check now.'],
    'spf-ok': ['SPF record found', 'Mail servers found', 'send.spf-ok.example.com', 'uses 1 of 10'],
    'spf-missing': ['No SPF record', 'Mail servers found'],
    'spf-multiple': ['More than one SPF record', 'Merge them into one'],
    'spf-syntax-error': ['SPF syntax error', 'notreal'],
    'spf-too-many-lookups': ['needs', 'receivers may reject', 'over the limit'],
    'spf-void-lookups': ['3 void DNS lookup'],
    'spf-include-no-spf': ['Included domain has no SPF', 'has no SPF record', 'nosp.example'],
    'spf-include-loop': ['include loop', 'includes itself'],
    'spf-macro': ['Not evaluated without a sender IP'],
    'spf-plus-all': ['Allows any sender (+all)', '+all lets any server'],
    'spf-question-all': ['Permissive ?all', '?all is unusually permissive'],
    'spf-nested-include': ['inner.spf-nested.example.com', 'uses 1 of 10', 'Mail servers found'],
    'spf-redirect': ['targets.spf-redirect.example.com', 'Mail servers found'],
    'spf-error-last-good': ["Couldn't check SPF. DNS lookup failed", 'Last successful check', 'Stale'],
    'spf-stale': ['Stale', 'SPF record found'],
    'mx-invalid-mixed-null': ['null MX record is mixed'],
    'mx-invalid-null-priority': ['null MX must use priority 0'],
    'dns-unrecognized-status': ["This DNS check result isn't recognized"],
    'before-parent': ['Mail servers found', 'mx.before.example.com', 'Not checked yet', 'Legacy'],
    'spf-mx-heavy': ['uses 6 of 10', 'SPF record found'],
    'spf-all-redirect-ignored': ['SPF record found', 'v=spf1 -all redirect='],
    'spf-deep-nesting': ['l3.spf-deep.example.com', 'total 3'],
    'spf-redirect-plusall-warning': ['Allows any sender (+all)', 'plus.spf-redir-plusall'],
    'spf-too-many-mx-names': ['Too many MX hostnames', '10 mail hosts'],
    'dns-check-loading': ['Updating DNS health', 'Checking', 'Sender policy (SPF)'],
};

const longChainScenes = new Set([
    'spf-too-many-lookups',
    'spf-void-lookups',
    'spf-error-last-good',
    'spf-nested-include',
    'spf-include-loop',
    'spf-deep-nesting',
    'spf-mx-heavy',
]);

async function shot(page, baseUrl, domainId, domainName, outPath, sceneFile, width) {
    await page.goto(`${baseUrl}/monitored-domains/${domainId}`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: domainName, level: 1 }).waitFor();
    await page.getByRole('heading', { name: 'DNS health' }).waitFor();
    const needles = expects[sceneFile] ?? ['DNS health'];
    for (const needle of needles) {
        try {
            await page.waitForFunction((n) => document.body.innerText.includes(n), needle, { timeout: 15000 });
        } catch {
            const body = await page.locator('main').innerText();
            throw new Error(`scene ${sceneFile} missing ${JSON.stringify(needle)} in:\n${body.slice(0, 1200)}`);
        }
    }
    if (sceneFile === 'spf-all-redirect-ignored') {
        const body = await page.locator('main').innerText();
        if (body.includes('ignored.spf-redirall.example.com') && body.includes('v=spf1 +all')) {
            throw new Error('spf-all-redirect-ignored should not expand redirect target hop');
        }
    }
    const expandScroll = longChainScenes.has(sceneFile) || width === 390;
    if (expandScroll) {
        await page.evaluate(() => {
            const roots = [document.querySelector('main'), document.body].filter(Boolean);
            for (const root of roots) {
                if (!(root instanceof HTMLElement)) {
                    continue;
                }
                for (const el of root.querySelectorAll('*')) {
                    if (!(el instanceof HTMLElement)) {
                        continue;
                    }
                    const oy = getComputedStyle(el).overflowY;
                    const ox = getComputedStyle(el).overflowX;
                    if (oy === 'auto' || oy === 'scroll' || ox === 'auto' || ox === 'scroll') {
                        el.style.overflow = 'visible';
                    }
                    if (el.style.maxHeight || getComputedStyle(el).maxHeight !== 'none') {
                        el.style.maxHeight = 'none';
                    }
                }
            }
        });
    }
    await page.screenshot({ path: outPath, fullPage: true });
    return page.locator('main').innerText();
}

async function main() {
    const scenes = loadScenes();
    const latest = readLatest();
    const dbPath = latest.database;
    const baseUrl = latest.url;
    fs.mkdirSync(outDir, { recursive: true });

    const manifest = [];
    const browser = await chromium.launch({ headless: true });
    try {
        for (const width of [1280, 390]) {
            const suffix = width === 390 ? '-mobile-390' : '-desktop';
            const context = await browser.newContext({
                viewport: { width, height: width === 390 ? 1200 : 800 },
            });
            const page = await context.newPage();
            await login(page, baseUrl);

            for (const scene of scenes) {
                const domainId = await ensureDomain(dbPath, scene.domain);
                await seedHealth(dbPath, domainId, scene);
                const outPath = path.join(outDir, `${scene.file}${suffix}.png`);
                const text = await shot(page, baseUrl, domainId, scene.domain.domain, outPath, scene.file, width);
                manifest.push({
                    file: `${scene.file}${suffix}.png`,
                    scene: scene.file,
                    width,
                    text: text.slice(0, 800),
                });
            }

            const pollDomain = 'dns-check-polling.example.com';
            const pollScene = scenes.find((s) => s.file === 'spf-ok');
            if (pollScene?.checks) {
                const pollId = await ensureDomain(dbPath, { domain: pollDomain, label: '' });
                const checked = pollScene.checked_at
                    ? `'${pollScene.checked_at.replace(/'/g, "''")}'`
                    : "datetime('now')";
                const checks = JSON.stringify(pollScene.checks).replace(/'/g, "''");
                await execSql(dbPath, `DELETE FROM domain_dns_health WHERE monitored_domain_id=${pollId};`);
                await execSql(
                    dbPath,
                    `INSERT INTO domain_dns_health (monitored_domain_id, checked_at, checks, created_at, updated_at)
                     VALUES (${pollId}, ${checked}, '${checks}', datetime('now'), datetime('now'));`,
                );
                await page.route(`${baseUrl}/monitored-domains/${pollId}/checks`, async (route) => {
                    if (route.request().method() === 'POST') {
                        await new Promise((r) => setTimeout(r, 2500));
                    }
                    await route.continue();
                });
                await page.goto(`${baseUrl}/monitored-domains/${pollId}`, { waitUntil: 'networkidle' });
                await page.getByRole('button', { name: 'Check now' }).click();
                const loadingPath = path.join(outDir, `dns-check-loading${suffix}.png`);
                await Promise.race([
                    page.getByText('Updating DNS health').waitFor({ timeout: 15000 }),
                    page.getByRole('button', { name: /Checking/ }).waitFor({ timeout: 15000 }),
                ]);
                await page.screenshot({ path: loadingPath, fullPage: true });
                const loadingText = await page.locator('main').innerText();
                if (!loadingText.includes('Updating DNS health') && !loadingText.includes('Checking')) {
                    throw new Error(`dns-check-loading missing pending UI in:\n${loadingText.slice(0, 800)}`);
                }
                await page.unroute(`${baseUrl}/monitored-domains/${pollId}/checks`);
                manifest.push({
                    file: `dns-check-loading${suffix}.png`,
                    scene: 'dns-check-loading',
                    width,
                    text: loadingText.slice(0, 800),
                });
            }

            await context.close();
        }
    } finally {
        await browser.close();
    }

    fs.writeFileSync(path.join(outDir, 'manifest.json'), JSON.stringify(manifest, null, 2));
    process.stdout.write(`wrote screenshots to ${outDir}\n`);
}

main().catch((err) => {
    process.stderr.write(`${err.stack || err}\n`);
    process.exit(1);
});
