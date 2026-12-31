#!/usr/bin/env node
/**
 * Capture M10 PR screenshots against the isolated verify server.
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
const outDir = path.join(repo, '_docs/pr-assets/m10');
const runsRoot = '/tmp/open-deliverability-verify';

function loadScenes() {
    const r = spawnSync('go', ['run', path.join(repo, 'scripts/m10-dns-health-seeds.go')], {
        encoding: 'utf8',
        cwd: repo,
    });
    if (r.status !== 0) {
        throw new Error(r.stderr || r.stdout || 'go run m10-dns-health-seeds.go failed');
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
         VALUES (2, '${esc(spec.domain)}', '${esc(spec.label || '')}', 'unknown', datetime('now'), datetime('now'));`,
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
    'before-parent': ['Mail servers found', 'SPF record found', 'v=spf1 -all', 'Not checked yet', 'DMARC policy'],
    'dmarc-ok-reject': ['DMARC enforced', 'Mail servers found', 'SPF record found', 'p=reject'],
    'dmarc-ok-quarantine': ['DMARC enforced', 'p=quarantine', 'Mail servers found'],
    'dmarc-ok-warn': ['pct is below 100', 'subdomain policy', 'Mail servers found', 'SPF record found'],
    'dmarc-none': ['Monitor only', 'p=none', 'Mail servers found'],
    'dmarc-missing': ['No DMARC record', '_dmarc', 'Mail servers found'],
    'dmarc-multiple': ['More than one DMARC record', '2 DMARC records', 'Record 1', 'Record 2', 'Mail servers found'],
    'dmarc-txt-order': ['DMARC enforced', 'p=reject', 'Mail servers found'],
    'dmarc-invalid': ['Invalid pct value', 'Mail servers found'],
    'dmarc-error-last-good': ["Couldn't check DMARC", 'Last successful check', 'Mail servers found'],
    'dmarc-org-fallback': [
        'reject (organizational domain)',
        'applies to this subdomain',
        'dmarc.test',
        'Mail servers found',
    ],
    'dmarc-org-fallback-sp-none': [
        'Not enforced for this subdomain',
        'reject (organizational domain)',
        'none (monitor only), applies to this subdomain',
        'To protect it, set sp=quarantine or sp=reject on example.co.uk',
        'example.co.uk',
        'Mail servers found',
    ],
    'dmarc-stale': ['Stale', 'DMARC enforced', 'Mail servers found'],
};

async function expandPageForFullScreenshot(page) {
    const docHeight = await page.evaluate(() => {
        document.getElementById('m10-fullpage-shot')?.remove();
        for (const el of document.querySelectorAll('[data-m10-shell], [data-m10-aside]')) {
            el.removeAttribute('data-m10-shell');
            el.removeAttribute('data-m10-aside');
        }
        const findAppShell = () => {
            const aside = document.querySelector('aside');
            if (aside?.parentElement instanceof HTMLElement && aside.parentElement.classList.contains('bg-stone-50')) {
                return aside.parentElement;
            }
            return document.querySelector('#app .flex.bg-stone-50, body .flex.bg-stone-50');
        };
        const openScroll = (el) => {
            el.style.overflow = 'visible';
            el.style.maxHeight = 'none';
            el.style.height = 'auto';
        };
        document.documentElement.style.height = 'auto';
        document.body.style.height = 'auto';
        const app = document.getElementById('app');
        if (app instanceof HTMLElement) {
            openScroll(app);
            app.style.minHeight = '100%';
        }
        const shell = findAppShell();
        if (shell instanceof HTMLElement) {
            shell.classList.remove('h-dvh');
            shell.setAttribute('data-m10-shell', '1');
            shell.style.height = 'auto';
            shell.style.overflow = 'visible';
        }
        for (const aside of document.querySelectorAll('aside')) {
            if (aside instanceof HTMLElement) {
                aside.classList.remove('h-full');
                aside.setAttribute('data-m10-aside', '1');
            }
        }
        for (const scroll of document.querySelectorAll('.overflow-y-auto, .overflow-x-auto')) {
            if (scroll instanceof HTMLElement) {
                openScroll(scroll);
            }
        }
        for (const el of document.querySelectorAll('[class*="max-h-"]')) {
            if (el instanceof HTMLElement) {
                el.style.maxHeight = 'none';
            }
        }
        for (const col of document.querySelectorAll(
            '.flex.min-h-0.min-w-0.flex-1.flex-col, .relative.flex.min-h-0.flex-1.flex-col',
        )) {
            if (col instanceof HTMLElement) {
                col.style.minHeight = 'auto';
                col.style.height = 'auto';
            }
        }

        return new Promise((resolve) => {
            requestAnimationFrame(() => {
                requestAnimationFrame(() => {
                    let measured = 0;
                    for (const el of document.querySelectorAll('main, footer')) {
                        const r = el.getBoundingClientRect();
                        measured = Math.max(measured, r.bottom + window.scrollY);
                    }
                    const column = document.querySelector('.flex.min-h-full.flex-col');
                    if (column instanceof HTMLElement) {
                        measured = Math.max(measured, column.offsetTop + column.scrollHeight);
                    }
                    resolve(measured + 16);
                });
            });
        });
    });
    await page.evaluate((contentHeight) => {
        const shell = document.querySelector('[data-m10-shell]');
        const pageBg = shell instanceof HTMLElement ? getComputedStyle(shell).backgroundColor : 'rgb(250, 250, 249)';
        const aside = document.querySelector('[data-m10-aside]');
        const asideBg = aside instanceof HTMLElement ? getComputedStyle(aside).backgroundColor : 'rgb(255, 255, 255)';

        const style = document.createElement('style');
        style.id = 'm10-fullpage-shot';
        style.textContent = `
.overflow-y-auto, .overflow-x-auto {
  overflow: visible !important;
  max-height: none !important;
  height: auto !important;
}
`;
        document.getElementById('m10-fullpage-shot')?.remove();
        document.head.appendChild(style);

        const paintFullHeight = (h) => {
            for (const el of [document.documentElement, document.body, document.getElementById('app')]) {
                if (el instanceof HTMLElement) {
                    el.style.height = 'auto';
                    el.style.minHeight = `${h}px`;
                    el.style.background = pageBg;
                }
            }
            if (shell instanceof HTMLElement) {
                shell.style.display = 'flex';
                shell.style.alignItems = 'stretch';
                shell.style.height = 'auto';
                shell.style.minHeight = `${h}px`;
                shell.style.background = pageBg;
                shell.style.overflow = 'visible';
            }
            if (aside instanceof HTMLElement) {
                aside.style.height = 'auto';
                aside.style.minHeight = `${h}px`;
                aside.style.background = asideBg;
            }
            const contentCol = shell?.querySelector('.flex.min-h-0.min-w-0.flex-1.flex-col');
            if (contentCol instanceof HTMLElement) {
                contentCol.style.background = pageBg;
                contentCol.style.minHeight = `${h}px`;
            }
        };

        let h = contentHeight;
        for (const el of document.querySelectorAll('main, footer')) {
            if (el instanceof HTMLElement) {
                const r = el.getBoundingClientRect();
                h = Math.max(h, r.bottom + window.scrollY + 16);
            }
        }
        paintFullHeight(h);
        document.documentElement.style.height = `${h}px`;
        document.body.style.height = `${h}px`;
    }, docHeight);
    await page.evaluate(
        () =>
            new Promise((resolve) => {
                requestAnimationFrame(() => requestAnimationFrame(resolve));
            }),
    );
}

async function shot(page, baseUrl, domainId, domainName, outPath, sceneFile) {
    await page.goto(`${baseUrl}/monitored-domains/${domainId}`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: domainName, level: 1 }).waitFor();
    await page.getByRole('heading', { name: 'DNS health' }).waitFor();
    const main = page.locator('main');
    const needles = expects[sceneFile] ?? ['DNS health'];
    const body = await main.innerText();
    for (const needle of needles) {
        if (!body.includes(needle)) {
            throw new Error(`scene ${sceneFile} missing ${JSON.stringify(needle)} in:\n${body.slice(0, 1200)}`);
        }
    }
    await expandPageForFullScreenshot(page);
    const shell = page.locator('[data-m10-shell]');
    if ((await shell.count()) > 0) {
        await shell.screenshot({ path: outPath });
    } else {
        await page.screenshot({ path: outPath, fullPage: true });
    }
    return main.innerText();
}

async function main() {
    const sceneOnly = process.env.SCENE_ONLY;
    const scenes = loadScenes().filter((s) => !sceneOnly || s.file === sceneOnly);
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
                const text = await shot(page, baseUrl, domainId, scene.domain.domain, outPath, scene.file);
                manifest.push({
                    file: `${scene.file}${suffix}.png`,
                    scene: scene.file,
                    width,
                    text: text.slice(0, 800),
                });
            }
            await context.close();
        }
    } finally {
        await browser.close();
    }

    const manifestPath = path.join(outDir, 'manifest.json');
    fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2));
    const fmt = spawnSync('pnpm', ['exec', 'vp', 'format', manifestPath], { cwd: repo, encoding: 'utf8' });
    if (fmt.status !== 0) {
        throw new Error(fmt.stderr || fmt.stdout || 'vp format manifest.json failed');
    }
    process.stdout.write(`wrote screenshots to ${outDir}\n`);
}

main().catch((err) => {
    process.stderr.write(`${err.stack || err}\n`);
    process.exit(1);
});
