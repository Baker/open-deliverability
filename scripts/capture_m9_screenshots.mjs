#!/usr/bin/env node
import { mkdir } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const outDir = path.join(root, '_docs/screenshots/m9');

async function shot(browser, { baseURL, name, width }) {
    const page = await browser.newPage();
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${baseURL}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('admin@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
    await page.goto(`${baseURL}/admin/blocklists`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: 'Blocklists' }).waitFor();
    const file = path.join(outDir, `${name}-${width}.png`);
    await page.screenshot({ path: file, fullPage: true });
    console.log('wrote', file);
    await page.close();
}

async function main() {
    await mkdir(outDir, { recursive: true });
    const browser = await chromium.launch();
    const jobs = [
        { baseURL: process.env.M9_BEFORE_URL ?? 'http://127.0.0.1:8001', name: 'before' },
        { baseURL: process.env.M9_AFTER_URL ?? 'http://127.0.0.1:8002', name: 'zone-health-states' },
    ];
    for (const job of jobs) {
        for (const width of [1280, 390]) {
            await shot(browser, { ...job, width });
        }
    }
    await browser.close();
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
