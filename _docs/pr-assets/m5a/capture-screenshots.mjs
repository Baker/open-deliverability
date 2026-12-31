#!/usr/bin/env node
/**
 * Seeds DNS-health showcase domains in the verify harness DB and captures PR screenshots.
 * Prereq: `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability launch`
 */
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..');
const control = path.join(repo, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');
const outDir = path.join(repo, '_docs/pr-assets/m5a');

const playwrightPath =
    process.env.PLAYWRIGHT_MODULE ??
    new URL('../../../../../../tmp/pw-capture/node_modules/playwright/index.js', import.meta.url).pathname;
const playwright = await import(playwrightPath);
const { chromium } = playwright.default ?? playwright;

function doctor() {
    const r = spawnSync(control, ['doctor'], { encoding: 'utf8' });
    if (r.status !== 0) throw new Error(r.stderr || r.stdout);
    const url = r.stdout.match(/url[=\s]+(\S+)/)?.[1];
    const database = r.stdout.match(/database[=\s]+(\S+)/)?.[1];
    if (!url || !database) throw new Error(`doctor output missing url/database:\n${r.stdout}`);
    return { url, database };
}

function sql(db, statement) {
    const r = spawnSync('sqlite3', [db, statement], { encoding: 'utf8' });
    if (r.status !== 0) throw new Error(r.stderr || r.stdout);
    return r.stdout.trim();
}

function seed(db) {
    sql(db, `DELETE FROM domain_dns_health; DELETE FROM monitored_domains;`);
    const teamId = sql(db, `SELECT current_team_id FROM users WHERE email = 'user@example.com';`);
    const now = new Date().toISOString().slice(0, 19).replace('T', ' ');
    const domains = [
        ['mx-ok', 'mx-ok.example.com', '{"mx":{"status":"ok","records":[{"host":"mx.example.com","priority":10}]}}'],
        ['null-mx', 'null-mx.example.com', '{"mx":{"status":"null_mx"}}'],
        ['none-nx', 'none-nx.example.com', '{"mx":{"status":"none","reason":"nxdomain"}}'],
        ['none-a', 'nodata.example.com', '{"mx":{"status":"none","reason":"nodata","fallback":{"a":{"state":"present","addrs":["203.0.113.10"]},"aaaa":{"state":"absent"}}}}'],
        ['none-aaaa', 'v6-only.example.com', '{"mx":{"status":"none","reason":"nodata","fallback":{"a":{"state":"absent"},"aaaa":{"state":"present","addrs":["2001:db8::9"]}}}}'],
        ['none-none', 'no-fallback.example.com', '{"mx":{"status":"none","reason":"nodata","fallback":{"a":{"state":"absent"},"aaaa":{"state":"absent"}}}}'],
        ['unknown', 'fallback-unknown.example.com', '{"mx":{"status":"none","reason":"nodata","fallback":{"a":{"state":"unchecked"},"aaaa":{"state":"unchecked"}}}}'],
        ['partial', 'partial-fallback.example.com', '{"mx":{"status":"none","reason":"nodata","fallback":{"a":{"state":"unchecked"},"aaaa":{"state":"present","addrs":["2001:db8::9"]}}}}'],
        ['mx-err', 'mx-error.example.com', '{"mx":{"status":"error"}}'],
        ['mixed-null', 'mixed-null.example.com', '{"mx":{"status":"error","reason":"mixed_null_mx"}}'],
        ['bad-null', 'bad-null.example.com', '{"mx":{"status":"error","reason":"invalid_null_mx"}}'],
        [
            'long-host',
            'long-mx.example.com',
            '{"mx":{"status":"ok","records":[{"host":"mail-relay-hostname-with-many-labels-and-a-very-long-subdomain-name.department.corporate-mail.example.com","priority":10}]}}',
        ],
    ];
    const ids = {};
    for (const [label, domain, checks] of domains) {
        sql(
            db,
            `INSERT INTO monitored_domains (team_id, label, domain, last_status, created_at, updated_at)
             VALUES (${teamId}, '${label}', '${domain}', 'unknown', '${now}', '${now}');`,
        );
        const id = sql(db, `SELECT id FROM monitored_domains WHERE domain = '${domain}';`);
        ids[label] = id;
        sql(
            db,
            `INSERT INTO domain_dns_health (monitored_domain_id, checked_at, checks, created_at, updated_at)
             VALUES (${id}, '${now}', '${checks}', '${now}', '${now}');`,
        );
    }
    return ids;
}

const shots = [
    { file: 'after-mx-ok.png', idKey: 'mx-ok', w: 1280 },
    { file: 'after-mx-null.png', idKey: 'null-mx', w: 1280 },
    { file: 'after-mx-none-nxdomain.png', idKey: 'none-nx', w: 1280 },
    { file: 'after-mx-none-nodata.png', idKey: 'none-a', w: 1280 },
    { file: 'after-mx-none-aaaa-only.png', idKey: 'none-aaaa', w: 1280 },
    { file: 'after-mx-none-no-fallback.png', idKey: 'none-none', w: 1280 },
    { file: 'after-mx-fallback-unknown.png', idKey: 'unknown', w: 1280 },
    { file: 'after-mx-fallback-partial.png', idKey: 'partial', w: 1280 },
    { file: 'after-mx-error.png', idKey: 'mx-err', w: 1280 },
    { file: 'after-mx-invalid-mixed.png', idKey: 'mixed-null', w: 1280 },
    { file: 'after-mx-invalid-null-priority.png', idKey: 'bad-null', w: 1280 },
    { file: 'after-mx-long-host.png', idKey: 'long-host', w: 1280 },
    { file: 'after-mx-none-aaaa-only-390w.png', idKey: 'none-aaaa', w: 390 },
    { file: 'after-mx-none-no-fallback-390w.png', idKey: 'none-none', w: 390 },
    { file: 'after-mx-fallback-unknown-390w.png', idKey: 'unknown', w: 390 },
    { file: 'after-mx-fallback-partial-390w.png', idKey: 'partial', w: 390 },
    { file: 'after-mx-invalid-null-priority-390w.png', idKey: 'bad-null', w: 390 },
    { file: 'after-mx-long-host-390w.png', idKey: 'long-host', w: 390 },
];

const neverCheckedId = () => {
    const { database } = doctor();
    const teamId = sql(database, `SELECT current_team_id FROM users WHERE email = 'user@example.com';`);
    const now = new Date().toISOString().slice(0, 19).replace('T', ' ');
    sql(
        database,
        `INSERT INTO monitored_domains (team_id, label, domain, last_status, created_at, updated_at)
         VALUES (${teamId}, 'fresh', 'never-checked.example.com', 'unknown', '${now}', '${now}');`,
    );
    return sql(database, `SELECT id FROM monitored_domains WHERE domain = 'never-checked.example.com';`);
};

async function main() {
    const { url, database } = doctor();
    const ids = seed(database);
    if (!ids['mx-ok']) throw new Error(`seed missing mx-ok id: ${JSON.stringify(ids)}`);
    fs.mkdirSync(outDir, { recursive: true });

    const browser = await chromium.launch();
    const baseContext = await browser.newContext();
    const page = await baseContext.newPage();
    await page.goto(`${url}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor({ timeout: 60_000 });
    const seen = [];
    for (const shot of shots) {
        await page.setViewportSize({ width: shot.w, height: 900 });
        const monitorID = ids[shot.idKey];
        if (!monitorID) throw new Error(`unknown shot id ${shot.idKey}`);
        await page.goto(`${url}/monitored-domains/${monitorID}`, { waitUntil: 'domcontentloaded' });
        try {
            await page.getByText('Mail servers (MX)').waitFor({ timeout: 15_000 });
        } catch (error) {
            const body = await page.locator('body').innerText();
            throw new Error(`shot ${shot.file} monitor ${monitorID}: ${body.slice(0, 500)}`);
        }
        await page.screenshot({ path: path.join(outDir, shot.file), fullPage: true });
        const text = await page.locator('section').filter({ hasText: 'Mail servers (MX)' }).innerText();
        seen.push({ shot: shot.file, text: text.replace(/\s+/g, ' ').slice(0, 220) });
    }

    const freshId = neverCheckedId();
    await page.goto(`${url}/monitored-domains/${freshId}`);
    await page.getByText('No DNS health check yet.').waitFor();
    await page.screenshot({ path: path.join(outDir, 'after-never-checked.png'), fullPage: true });

    await browser.close();
    console.log(JSON.stringify({ url, seen }, null, 2));
}

await main();