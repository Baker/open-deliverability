import { chromium } from '../.cursor/skills/verify-open-deliverability/bin/node_modules/.pnpm/playwright@1.62.0/node_modules/playwright/index.mjs';
import { execSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');
const outDir = path.join(repoRoot, '.github', 'pr-assets', 'm6');
const ctl = path.join(repoRoot, '.cursor/skills/verify-open-deliverability/bin/control-open-deliverability');

fs.mkdirSync(outDir, { recursive: true });

const DESKTOP_VIEWPORT = { width: 1280, height: 1100 };
const MOBILE_VIEWPORT = { width: 390, height: 844 };
const GROUP_HELPER = /Monitors in a selected group, including ones added later, are included/;

function run(cmd) {
    execSync(cmd, { cwd: repoRoot, stdio: 'inherit' });
}

console.log('Building frontend assets for verification screenshots…');
run('pnpm run build');

function sqlite(query) {
    const doctorOut = execSync(`${ctl} doctor`, { cwd: repoRoot, encoding: 'utf8' });
    const dbPath = doctorOut.match(/ok database=(\S+)/)?.[1];
    if (!dbPath) {
        throw new Error('verification database path not found');
    }
    execSync(`sqlite3 ${JSON.stringify(dbPath)} ${JSON.stringify(query)}`, { cwd: repoRoot, stdio: 'inherit' });
}

let doctorOut = '';
try {
    doctorOut = execSync(`${ctl} doctor`, { cwd: repoRoot, encoding: 'utf8' });
} catch {
    doctorOut = '';
}
let baseURL = doctorOut.match(/ok url=(https?:\/\/\S+)/i)?.[1]?.trim();
if (!baseURL) {
    run(`${ctl} cleanup || true`);
    const launchOut = execSync(`${ctl} launch`, { cwd: repoRoot, encoding: 'utf8' });
    baseURL = launchOut.match(/URL=(https?:\/\/\S+)/)?.[1]?.trim();
}
if (!baseURL) {
    console.error('could not determine verification URL');
    process.exit(1);
}

const browser = await chromium.launch();
async function shot(name, viewport) {
    const context = await browser.newContext({ viewport });
    const page = await context.newPage();
    await page.goto(`${baseURL}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL('**/dashboard');
    return { page, context, name };
}

async function gotoSettings(page, base) {
    await page.goto(`${base}/settings`);
    await page.getByRole('heading', { name: 'Settings' }).waitFor();
}

async function scrollToTop(page) {
    await page.evaluate(() => {
        window.scrollTo(0, 0);
        document.documentElement.scrollTop = 0;
        document.body.scrollTop = 0;
        document.querySelectorAll('.overflow-y-auto').forEach((el) => {
            el.scrollTop = 0;
        });
    });
    await page.waitForFunction(() => {
        const areas = [...document.querySelectorAll('.overflow-y-auto')];
        return window.scrollY === 0 && areas.every((el) => el.scrollTop === 0);
    });
}

/** Let the settings page grow past the mobile viewport for a full-height screenshot. */
async function unlockMobileScrollLayout(page) {
    await scrollToTop(page);
    await page.evaluate(() => {
        document.querySelectorAll('.overflow-y-auto').forEach((el) => {
            el.style.overflow = 'visible';
            el.style.height = 'auto';
            el.style.maxHeight = 'none';
        });
        document.querySelectorAll('.h-dvh').forEach((el) => {
            el.style.height = 'auto';
            el.style.minHeight = 'auto';
        });
        document.querySelectorAll('.min-h-0').forEach((el) => {
            el.style.minHeight = 'auto';
        });
    });
}

async function capture(page, filename) {
    await scrollToTop(page);
    await page.screenshot({ path: path.join(outDir, filename), fullPage: true });
}

async function captureMobile(page, filename) {
    await page.getByRole('heading', { name: 'Settings' }).waitFor({ state: 'attached' });
    await page.getByRole('heading', { name: 'Listing alerts' }).waitFor({ state: 'attached' });
    await page.getByRole('button', { name: 'Save' }).waitFor({ state: 'attached' });
    await unlockMobileScrollLayout(page);
    const docHeight = await page.evaluate(() => {
        const root = document.documentElement;
        return Math.max(root.scrollHeight, root.offsetHeight, document.body.scrollHeight, document.body.offsetHeight);
    });
    const shotHeight = Math.max(MOBILE_VIEWPORT.height, docHeight);
    await page.setViewportSize({ width: MOBILE_VIEWPORT.width, height: shotHeight });
    await scrollToTop(page);
    await page.screenshot({
        path: path.join(outDir, filename),
        fullPage: true,
    });
}

async function clickWithoutScroll(locator) {
    await locator.evaluate((el) => {
        if (el instanceof HTMLElement) {
            el.click();
        }
    });
}

async function prepareSelectedScope(page, { mobile = false } = {}) {
    const radio = page.getByRole('radio', { name: /Only these monitors/ });
    if (mobile) {
        await clickWithoutScroll(radio);
    } else {
        await radio.check({ force: true });
    }
    await page.getByText(GROUP_HELPER).waitFor({ state: 'attached', timeout: 30_000 });
}

async function prepareSelectedScopeMobile(page) {
    await prepareSelectedScope(page, { mobile: true });
}

// All monitors mode (default)
{
    const { page, context } = await shot('all-desktop', DESKTOP_VIEWPORT);
    await gotoSettings(page, baseURL);
    await page.getByRole('radio', { name: /All monitors/ }).check();
    await page.getByRole('button', { name: 'Save' }).waitFor();
    await capture(page, 'settings-scope-all-desktop.png');
    await context.close();

    const mobile = await browser.newContext({ viewport: MOBILE_VIEWPORT });
    const mpage = await mobile.newPage();
    await mpage.goto(`${baseURL}/login`);
    await mpage.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await mpage.getByLabel('Password').fill('password');
    await mpage.getByRole('button', { name: 'Log in' }).click();
    await mpage.waitForURL('**/dashboard');
    await gotoSettings(mpage, baseURL);
    await clickWithoutScroll(mpage.getByRole('radio', { name: /All monitors/ }));
    await mpage.getByRole('button', { name: 'Save' }).waitFor({ state: 'attached' });
    await captureMobile(mpage, 'settings-scope-all-mobile.png');
    await mobile.close();
}

// Seed monitor + group for selected mode
sqlite(
    "insert or ignore into monitored_ips (team_id, label, address, kind, last_status, created_at, updated_at) values ((select current_team_id from users where email = 'user@example.com'), 'edge', '203.0.113.99', 'ipv4', 'unknown', datetime('now'), datetime('now'));",
);
sqlite(
    "insert or ignore into groups (team_id, name, created_at, updated_at) values ((select current_team_id from users where email = 'user@example.com'), 'pool', datetime('now'), datetime('now'));",
);

// Selected with picks (check IP + save via form state - use checkboxes on reload after POST)
{
    const ctx = await browser.newContext({ viewport: DESKTOP_VIEWPORT });
    const page = await ctx.newPage();
    await page.goto(`${baseURL}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL('**/dashboard');
    await gotoSettings(page, baseURL);
    await prepareSelectedScope(page);
    await page.locator('input[name="listing_alert_scope_monitored_ip_id[]"]').first().check();
    await page
        .locator('fieldset legend:text-is("Groups")')
        .locator('..')
        .locator('input[type=checkbox]')
        .first()
        .check();
    await page.getByRole('button', { name: 'Save' }).waitFor();
    await capture(page, 'settings-scope-selected-desktop.png');
    await ctx.close();

    const mobile = await browser.newContext({ viewport: MOBILE_VIEWPORT });
    const mpage = await mobile.newPage();
    await mpage.goto(`${baseURL}/login`);
    await mpage.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await mpage.getByLabel('Password').fill('password');
    await mpage.getByRole('button', { name: 'Log in' }).click();
    await mpage.waitForURL('**/dashboard');
    await gotoSettings(mpage, baseURL);
    await prepareSelectedScopeMobile(mpage);
    await clickWithoutScroll(mpage.locator('input[name="listing_alert_scope_monitored_ip_id[]"]').first());
    await clickWithoutScroll(
        mpage.locator('fieldset legend:text-is("Groups")').locator('..').locator('input[type=checkbox]').first(),
    );
    await mpage.getByRole('button', { name: 'Save' }).waitFor({ state: 'attached' });
    await captureMobile(mpage, 'settings-scope-selected-mobile.png');
    await mobile.close();
}

// Empty selected (no checkboxes)
{
    const ctx = await browser.newContext({ viewport: DESKTOP_VIEWPORT });
    const page = await ctx.newPage();
    await page.goto(`${baseURL}/login`);
    await page.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Log in' }).click();
    await page.waitForURL('**/dashboard');
    await gotoSettings(page, baseURL);
    await prepareSelectedScope(page);
    await page.getByRole('button', { name: 'Save' }).waitFor();
    await capture(page, 'settings-scope-selected-empty-desktop.png');
    await ctx.close();

    const mobile = await browser.newContext({ viewport: MOBILE_VIEWPORT });
    const mpage = await mobile.newPage();
    await mpage.goto(`${baseURL}/login`);
    await mpage.getByRole('textbox', { name: 'Email' }).fill('user@example.com');
    await mpage.getByLabel('Password').fill('password');
    await mpage.getByRole('button', { name: 'Log in' }).click();
    await mpage.waitForURL('**/dashboard');
    await gotoSettings(mpage, baseURL);
    await prepareSelectedScopeMobile(mpage);
    await mpage.getByRole('button', { name: 'Save' }).waitFor({ state: 'attached' });
    await captureMobile(mpage, 'settings-scope-selected-empty-mobile.png');
    await mobile.close();
}

await browser.close();
run(`${ctl} cleanup`);

// Test output image
if (process.env.SKIP_TEST_CAPTURE === '1') {
    console.log('Wrote settings screenshots to', outDir);
    process.exit(0);
}

const testLog = execSync(
    'go test -v ./tests/feature -run "TestListingAlertScope|TestSettingsListingAlertScopeRejectsZeroIDs|TestSaveTeamListingAlertScope" -count=1',
    { cwd: repoRoot, encoding: 'utf8' },
);
const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{font:14px/1.4 ui-monospace,Menlo,monospace;padding:1rem;white-space:pre-wrap}</style></head><body>${testLog.replace(/&/g, '&amp;').replace(/</g, '&lt;')}</body></html>`;
fs.writeFileSync(path.join(outDir, 'listing-alert-scope-tests.html'), html);
const tb = await chromium.launch();
const tctx = await tb.newContext({ viewport: { width: 900, height: 600 } });
const tpage = await tctx.newPage();
await tpage.goto(`file://${path.join(outDir, 'listing-alert-scope-tests.html')}`);
await tpage.screenshot({ path: path.join(outDir, 'listing-alert-scope-tests.png'), fullPage: true });
await tb.close();

// Digest email preview
const digestHtml = path.join(outDir, 'listing-alert-scoped-digest.html');
if (fs.existsSync(digestHtml)) {
    const db = await chromium.launch();
    const dctx = await db.newContext({ viewport: { width: 720, height: 900 } });
    const dpage = await dctx.newPage();
    await dpage.goto(`file://${digestHtml}`);
    await dpage.screenshot({ path: path.join(outDir, 'listing-alert-scoped-digest.png'), fullPage: true });
    await db.close();
}

console.log('Wrote screenshots to', outDir);
