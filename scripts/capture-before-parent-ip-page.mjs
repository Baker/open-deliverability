#!/usr/bin/env node
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';

const baseUrl = process.argv[2];
const outDir = process.argv[3];
const ipId = process.argv[4];
const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const require = createRequire(import.meta.url);
const { chromium } = require(
    path.join(
        repo,
        '.cursor/skills/verify-open-deliverability/bin/node_modules/.pnpm/playwright@1.62.0/node_modules/playwright',
    ),
);

async function login(page) {
    await page.goto(`${baseUrl}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByRole('textbox', { name: 'Password' }).fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
}

const browser = await chromium.launch({ headless: true });
for (const width of [1280, 390]) {
    const suffix = width === 390 ? '-mobile-390' : '-desktop';
    const page = await browser.newPage({ viewport: { width, height: width === 390 ? 1200 : 800 } });
    await login(page);
    await page.goto(`${baseUrl}/monitored-ips/${ipId}`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: '203.0.113.50', level: 1 }).waitFor();
    await page
        .getByRole('heading', { name: 'Reverse DNS' })
        .waitFor({ state: 'detached', timeout: 3000 })
        .catch(() => {});
    await page.screenshot({ path: path.join(outDir, `before-parent${suffix}.png`), fullPage: true });
    await page.close();
}
await browser.close();
process.stdout.write(`wrote before-parent screenshots to ${outDir}\n`);
