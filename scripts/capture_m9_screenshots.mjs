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

const viewports = [
    { width: 1280, height: 900 },
    { width: 390, height: 844 },
];

async function login(page, baseURL) {
    await page.goto(`${baseURL}/login`, { waitUntil: 'networkidle', timeout: 60_000 });
    await page.locator('input[name="email"]').waitFor({ state: 'visible', timeout: 120_000 });
    await page.locator('input[name="email"]').fill('admin@example.com');
    await page.locator('input[name="password"]').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.getByRole('heading', { name: 'Dashboard' }).waitFor();
}

async function openCatalog(page, baseURL) {
    await page.goto(`${baseURL}/admin/blocklists`, { waitUntil: 'networkidle' });
    await page.getByRole('heading', { name: 'Blocklists' }).waitFor();
}

async function scrollBlocklists(page, windowScrollY = 0) {
    const lists = page.locator('#blocklists');
    await lists.scrollIntoViewIfNeeded();
    if (windowScrollY > 0) {
        await page.evaluate((y) => window.scrollBy(0, y), windowScrollY);
    }
    await page.waitForTimeout(200);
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

async function catalogViewportShot(page, name, width, windowScrollY = 0) {
    await scrollBlocklists(page, windowScrollY);
    const file = path.join(outDir, `${name}-${width}.png`);
    await page.screenshot({ path: file });
    return file;
}

async function captureRowShots(browser, { baseURL, shots }) {
    const page = await browser.newPage();
    await login(page, baseURL);
    for (const { width, height } of viewports) {
        await page.setViewportSize({ width, height });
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
    for (const { width, height } of viewports) {
        await page.setViewportSize({ width, height });
        await openCatalog(page, baseURL);
        await filterTo(page, 'PSBL');
        await page.getByRole('button', { name: 'Edit' }).first().click();
        const dialog = page.locator('dialog[open]').last();
        await dialog.getByRole('heading', { name: /Edit PSBL/ }).waitFor();
        await dialog.locator('input[name="test_target"]').fill('127.0.0.1');
        await dialog.getByRole('button', { name: 'Save' }).click();
        await dialog.getByText(/must-not-be-listed probe/i).waitFor({ state: 'visible', timeout: 15_000 });
        const file = path.join(outDir, `edit-test-target-negative-probe-${width}.png`);
        await dialog.screenshot({ path: file });
        console.log('wrote', file);
        await dialog.getByRole('button', { name: 'Cancel' }).click();

        await openCatalog(page, baseURL);
        await filterTo(page, 'Spamhaus ZEN IPv6');
        await page.getByRole('button', { name: 'Edit' }).first().click();
        const dialog2 = page.locator('dialog[open]').last();
        await dialog2.locator('input[name="test_target"]').fill('127.0.0.2');
        await dialog2.getByRole('button', { name: 'Save' }).click();
        await dialog2.getByText(/IPv6 address for this list/i).waitFor({ state: 'visible', timeout: 15_000 });
        const file2 = path.join(outDir, `edit-test-target-wrong-family-${width}.png`);
        await dialog2.screenshot({ path: file2 });
        console.log('wrote', file2);
        await dialog2.getByRole('button', { name: 'Cancel' }).click();
    }
    await page.close();
}

async function main() {
    await mkdir(outDir, { recursive: true });
    const browser = await chromium.launch();
    const phase = process.env.M9_PHASE ?? 'all';
    const beforeURL = process.env.M9_BEFORE_URL ?? 'http://127.0.0.1:8001';
    const afterURL = process.env.M9_AFTER_URL ?? 'http://127.0.0.1:8002';

    const rowShots = [
        { fileName: 'healthy-wildcard-uncheck-s5h', rowLabel: 's5h.net', query: 'all.s5h.net' },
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

    if (phase === 'all' || phase === 'before') {
        const page = await browser.newPage();
        await login(page, beforeURL);
        for (const { width, height } of viewports) {
            await page.setViewportSize({ width, height });
            await openCatalog(page, beforeURL);
            console.log('wrote', await catalogViewportShot(page, 'before', width, 0));
            // Caption in PR: "Before the first check"
        }
        await page.close();
    }

    if (phase === 'all' || phase === 'after') {
        const page = await browser.newPage();
        await login(page, afterURL);
        for (const { width, height } of viewports) {
            await page.setViewportSize({ width, height });
            await openCatalog(page, afterURL);
            console.log('wrote', await catalogViewportShot(page, 'zone-health-states', width, 280));
            await openCatalog(page, afterURL);
            await filterTo(page, 'domain');
            console.log('wrote', await catalogViewportShot(page, 'zone-health-states-2', width, 120));
        }
        await page.close();
        await captureRowShots(browser, { baseURL: afterURL, shots: rowShots });
        await captureEditValidation(browser, afterURL);
    }

    await browser.close();
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
