#!/usr/bin/env node
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const playwright = await import(
    pathToFileURL(path.join(root, '.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.js'))
        .href
);
const { chromium } = playwright.default ?? playwright;
const outDir = path.join(root, '_docs/screenshots/m9');
const baseURL = process.env.M9_AFTER_URL ?? 'http://127.0.0.1:8002';

const browser = await chromium.launch();
const page = await browser.newPage();
await page.goto(`${baseURL}/login`, { waitUntil: 'networkidle' });
await page.getByRole('textbox', { name: 'Email' }).fill('admin@example.com');
await page.getByLabel('Password').fill('password');
await page.getByRole('button', { name: 'Log in' }).click();
await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${baseURL}/admin/blocklists`, { waitUntil: 'networkidle' });
    await page.getByRole('button', { name: 'Add a list' }).click();
    const dialog = page.locator('dialog[open]').last();
    await dialog.locator('input[name="name"]').fill('Validation screenshot list');
    await dialog.locator('select[name="kind"]').selectOption('ipv4');
    await dialog.locator('input[name="zone"]').fill(`screenshot-${width}.invalid.example`);
    await dialog.locator('input[name="test_target"]').fill('127.0.0.1');
    await dialog.getByRole('button', { name: 'Add list' }).click();
    await dialog.locator('p.text-red-700, p.dark\\:text-red-300').first().waitFor({ timeout: 15_000 });
    const file = path.join(outDir, `edit-test-target-validation-error-${width}.png`);
    await dialog.screenshot({ path: file });
    console.log('wrote', file);
    await page.keyboard.press('Escape');
}
await browser.close();
