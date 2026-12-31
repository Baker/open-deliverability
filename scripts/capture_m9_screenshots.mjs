#!/usr/bin/env node
import { mkdir } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const playwrightEntry = path.join(
    root,
    '.cursor/skills/verify-open-deliverability/bin/node_modules/playwright/index.js',
);
const playwright = await import(pathToFileURL(playwrightEntry).href);
const { chromium } = playwright.default ?? playwright;
const outDir = path.join(root, '_docs/screenshots/m9');

async function login(page, baseURL) {
    await page.goto(`${baseURL}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('admin@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
}

async function openCatalog(page, baseURL) {
    await page.goto(`${baseURL}/admin/blocklists`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: 'Blocklists' }).waitFor();
}

async function scrollListsIntoView(page) {
    const lists = page.locator('#blocklists');
    await lists.scrollIntoViewIfNeeded();
    await page.evaluate(() => {
        const el = document.getElementById('blocklists');
        if (el) {
            el.scrollIntoView({ block: 'start' });
        }
        window.scrollTo(0, document.body.scrollHeight);
        if (el) {
            el.scrollIntoView({ block: 'start' });
        }
    });
    await page.waitForTimeout(300);
}

async function filterTo(page, query) {
    const box = page.getByRole('searchbox', { name: 'Filter lists' });
    await box.fill('');
    if (query) {
        await box.fill(query);
    }
}

async function rowShot(page, fileName, rowLabel, width) {
    const row = page.locator('#blocklists li').filter({ hasText: rowLabel }).first();
    await row.scrollIntoViewIfNeeded();
    await row.waitFor({ state: 'visible' });
    const file = path.join(outDir, `${fileName}-${width}.png`);
    await row.screenshot({ path: file });
    return file;
}

async function fullShot(page, name, width) {
    const file = path.join(outDir, `${name}-${width}.png`);
    await scrollListsIntoView(page);
    const main = page.locator('main').first();
    await main.waitFor({ state: 'visible' });
    await main.screenshot({ path: file });
    return file;
}

async function captureRowShots(browser, { baseURL, shots }) {
    const page = await browser.newPage();
    await login(page, baseURL);
    for (const width of [1280, 390]) {
        await page.setViewportSize({ width, height: 900 });
        for (const { fileName, rowLabel, query } of shots) {
            await openCatalog(page, baseURL);
            await filterTo(page, query);
            const file = await rowShot(page, fileName, rowLabel, width);
            console.log('wrote', file);
        }
    }
    await page.close();
}

async function captureEditValidation(browser, baseURL) {
    const page = await browser.newPage();
    await login(page, baseURL);
    for (const width of [1280, 390]) {
        await page.setViewportSize({ width, height: 900 });
        await openCatalog(page, baseURL);
        await page.getByRole('button', { name: 'Add a list' }).click();
        const dialog = page.locator('dialog[open]').last();
        await dialog.locator('input[name="name"]').fill('Validation screenshot list');
        await dialog.locator('select[name="kind"]').selectOption('ipv4');
        await dialog.locator('input[name="zone"]').fill('screenshot.invalid.example');
        await dialog.locator('input[name="test_target"]').fill('127.0.0.1');
        await dialog.getByRole('button', { name: 'Add list' }).click();
        await dialog.getByText(/must-not-be-listed/i).waitFor({ state: 'visible', timeout: 15_000 });
        const file = path.join(outDir, `edit-test-target-validation-error-${width}.png`);
        await dialog.screenshot({ path: file });
        console.log('wrote', file);
        await dialog.getByRole('button', { name: 'Cancel' }).click();
    }
    await page.close();
}

async function main() {
    await mkdir(outDir, { recursive: true });
    const browser = await chromium.launch();
    const beforeURL = process.env.M9_BEFORE_URL ?? 'http://127.0.0.1:8001';
    const afterURL = process.env.M9_AFTER_URL ?? 'http://127.0.0.1:8002';

    const rowShots = [
        { fileName: 'healthy-zen-ipv6', rowLabel: 'Spamhaus ZEN IPv6', query: 'Spamhaus ZEN IPv6' },
        { fileName: 'unhealthy-wildcard-dronebl', rowLabel: 'DroneBL', query: 'dnsbl.dronebl.org' },
        { fileName: 'healthy-zen', rowLabel: 'Spamhaus ZEN', query: 'Spamhaus ZEN' },
        { fileName: 'stale-timeout-barracuda', rowLabel: 'Barracuda', query: 'Barracuda' },
        { fileName: 'unhealthy-clean-spamcop', rowLabel: 'SpamCop', query: 'SpamCop' },
        { fileName: 'unhealthy-error-psbl', rowLabel: 'PSBL', query: 'PSBL' },
        { fileName: 'unhealthy-policy-uribl', rowLabel: 'URIBL', query: 'multi.uribl.com' },
        { fileName: 'unknown-surbl', rowLabel: 'SURBL', query: 'SURBL' },
        { fileName: 'skipped-disabled-dbl', rowLabel: 'Spamhaus DBL', query: 'Spamhaus DBL' },
        { fileName: 'skipped-keyed-abusix', rowLabel: 'Abusix Spam', query: 'Abusix Spam' },
    ];

    for (const width of [1280, 390]) {
        const page = await browser.newPage();
        await page.setViewportSize({ width, height: 900 });
        await login(page, beforeURL);
        await openCatalog(page, beforeURL);
        await scrollListsIntoView(page);
        console.log('wrote', await fullShot(page, 'before', width));
        await page.close();
    }

    {
        const page = await browser.newPage();
        await login(page, afterURL);
        for (const width of [1280, 390]) {
            await page.setViewportSize({ width, height: 900 });
            await openCatalog(page, afterURL);
            await scrollListsIntoView(page);
            console.log('wrote', await fullShot(page, 'zone-health-states', width));
        }
        await page.close();
    }

    await captureRowShots(browser, { baseURL: afterURL, shots: rowShots });
    await captureEditValidation(browser, afterURL);

    await browser.close();
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
