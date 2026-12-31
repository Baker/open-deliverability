#!/usr/bin/env node
import { spawn, spawnSync } from 'node:child_process';
import crypto from 'node:crypto';
import dgram from 'node:dgram';
import fs from 'node:fs';
import net from 'node:net';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repo = findRepo(scriptDir);
const runsRoot = '/tmp/open-deliverability-verify';
const artifactsRoot = path.join(repo, 'storage/framework/verify-artifacts');

const command = process.argv[2];
try {
    if (command === 'launch') await launch();
    else if (command === 'doctor') await doctor();
    else if (command === 'cleanup') await cleanup();
    else if (command === 'db') db(parseFlags(process.argv.slice(3)));
    else if (command === 'browser') await browser(process.argv.slice(3));
    else if (command === 'drive') await drive();
    else if (command === 'daemon') await daemon();
    else if (command === 'dns-stub') await dnsStub(process.argv[3]);
    else {
        process.stderr.write('usage: control-open-deliverability <launch|doctor|cleanup|drive|db|browser> ...\n');
        process.exit(2);
    }
} catch (error) {
    process.stderr.write(`${error.message}\n`);
    process.exit(1);
}

function findRepo(start) {
    let dir = start;
    while (dir !== path.dirname(dir)) {
        if (fs.existsSync(path.join(dir, 'go.mod')) && fs.existsSync(path.join(dir, 'routes/web.go'))) {
            return dir;
        }
        dir = path.dirname(dir);
    }
    throw new Error('could not find the Open Deliverability repo from the helper path');
}

async function launch() {
    fs.mkdirSync(runsRoot, { recursive: true });
    const previous = readLatest();
    if (previous && alive(previous.pid)) {
        throw new Error(
            `a verification server is already running at ${previous.url} (pid ${previous.pid}). Run cleanup before launch. This harness will not drive that process or the app on port 8000.`,
        );
    }

    const id = `${Date.now().toString(36)}-${Math.random().toString(16).slice(2, 8)}`;
    const home = path.join(runsRoot, id);
    fs.mkdirSync(home, { recursive: true });
    const database = path.join(home, 'database.sqlite');
    const port = await freePort();
    const url = `http://127.0.0.1:${port}`;
    const assets = await ensureAssets();
    let dns;
    let state;
    try {
        dns = await startDnsStub(home);
        const env = serverEnv(url, port, database, dns.nameserver);

        process.stderr.write('migrating the isolated database\n');
        runGo(['migrate'], env);
        process.stderr.write('creating local accounts\n');
        runGo(['dev:users'], env);

        const logPath = path.join(home, 'server.log');
        const logFd = fs.openSync(logPath, 'a');
        const child = spawn('go', ['run', '.'], {
            cwd: repo,
            env,
            detached: true,
            stdio: ['ignore', logFd, logFd],
        });
        child.unref();
        fs.closeSync(logFd);
        if (!child.pid) throw new Error('the server process did not start');

        state = {
            pid: child.pid,
            port,
            url,
            database,
            assetMode: assets.mode,
            log: logPath,
            browserPid: null,
            dnsPid: dns.pid,
            dnsPort: dns.port,
            repo,
            revision: revision(),
        };
        writeState(home, state);
        fs.writeFileSync(path.join(runsRoot, 'latest'), `${home}\n`);
        await waitReady(state);
    } catch (error) {
        if (state?.pid) killTree(state.pid);
        if (dns?.pid) killTree(dns.pid);
        fs.rmSync(home, { recursive: true, force: true });
        clearLatest(home);
        throw error;
    }

    process.stdout.write(`OD_VERIFY_HOME=${home}\nURL=${url}\nrevision=${state.revision}\nasset=${state.assetMode}\n`);
}

async function doctor() {
    const state = loadState();
    const problems = [];
    if (!alive(state.pid)) problems.push(`server pid ${state.pid} is not running`);
    if (!state.dnsPid || !alive(state.dnsPid)) problems.push('DNS stub is not running');
    if (state.database === path.join(repo, 'storage/database.sqlite')) {
        problems.push('database is the shared storage/database.sqlite');
    }
    if (!fs.existsSync(state.database)) problems.push(`database file is missing: ${state.database}`);
    const inodes = listeningInodes(state.port);
    if (inodes.length === 0) problems.push(`nothing is listening on ${state.port}`);
    else if (!ownsInode(state.pid, inodes)) problems.push(`port ${state.port} is not owned by pid ${state.pid}`);

    let loginStatus = 0;
    let loginBody = '';
    try {
        const login = await fetchText(`${state.url}/login`);
        loginStatus = login.status;
        loginBody = login.body;
    } catch (error) {
        problems.push(`GET /login failed: ${error.message}`);
    }
    if (loginStatus !== 200) problems.push(`GET /login returned ${loginStatus}`);
    if (!loginBody.includes('Auth/Login')) problems.push('GET /login did not render Auth/Login');
    const asset = assetPath(loginBody);
    if (!asset) problems.push('GET /login did not reference a frontend script');
    else {
        try {
            const script = await fetchText(new URL(asset, state.url).toString());
            if (script.status !== 200) problems.push(`frontend script ${asset} returned ${script.status}`);
        } catch (error) {
            problems.push(`frontend script ${asset} failed: ${error.message}`);
        }
    }

    if (problems.length > 0) {
        throw new Error(problems.map((problem) => `not worth driving: ${problem}`).join('\n'));
    }
    process.stdout.write(
        `ok url=${state.url}\nok pid=${state.pid}\nok database=${state.database}\nok dns=127.0.0.1:${state.dnsPort}\nok login=Auth/Login\nok asset=${state.assetMode}\nok revision=${state.revision}\n`,
    );
}

async function cleanup() {
    const home = resolveHome(false);
    if (!home || !fs.existsSync(path.join(home, 'state.json'))) {
        process.stdout.write('no verification instance to stop\n');
        process.stdout.write(`kept artifacts in ${artifactsRoot}\n`);
        return;
    }
    const state = JSON.parse(fs.readFileSync(path.join(home, 'state.json'), 'utf8'));
    if (state.browserPid) killTree(state.browserPid);
    if (state.dnsPid) killTree(state.dnsPid);
    if (state.pid) killTree(state.pid);
    await sleep(300);
    for (const pid of [state.browserPid, state.dnsPid, state.pid]) {
        if (pid && alive(pid)) {
            try {
                process.kill(-pid, 'SIGKILL');
            } catch {
                try {
                    process.kill(pid, 'SIGKILL');
                } catch {
                    // already gone
                }
            }
        }
    }
    const socket = path.join(home, 'browser.sock');
    fs.rmSync(socket, { force: true });
    fs.rmSync(home, { recursive: true, force: true });
    clearLatest(home);
    process.stdout.write(`stopped verification instance ${state.url ?? home}\n`);
    process.stdout.write(`kept artifacts in ${artifactsRoot}\n`);
}

function db(flags) {
    const sql = (flags.sql ?? '').trim().replace(/;+\s*$/, '');
    if (!/^select\b/i.test(sql) || sql.includes(';')) {
        throw new Error('db only runs a single SELECT');
    }
    const state = loadState();
    const result = spawnSync(
        'python3',
        [
            '-c',
            `import sqlite3, sys
con = sqlite3.connect(sys.argv[1], uri=True)
cur = con.execute(sys.argv[2])
print("\\t".join(col[0] for col in cur.description))
for row in cur:
    print("\\t".join("" if value is None else str(value) for value in row))
`,
            `file:${state.database}?mode=ro`,
            sql,
        ],
        { encoding: 'utf8' },
    );
    if (result.status !== 0) throw new Error(result.stderr.trim() || 'sqlite query failed');
    process.stdout.write(result.stdout);
    if (flags.expect !== undefined && !result.stdout.split('\n').includes(flags.expect)) {
        throw new Error(`db result did not contain the line ${JSON.stringify(flags.expect)}`);
    }
}

async function browser(argv) {
    const action = argv[0];
    if (!action) throw new Error('browser needs a subcommand');
    if (action === 'daemon') throw new Error('browser daemon is internal');
    const flags = {};
    const positional = [];
    for (let i = 1; i < argv.length; i += 1) {
        const token = argv[i];
        if (token.startsWith('--')) {
            const key = token.slice(2);
            const value = argv[i + 1];
            if (
                (key === 'aria' || key === 'totp' || key === 'contains') &&
                (value === undefined || value.startsWith('--'))
            ) {
                flags[key] = 'true';
            } else {
                if (value === undefined || value.startsWith('--')) throw new Error(`${token} needs a value`);
                flags[key] = value;
                i += 1;
            }
        } else {
            positional.push(token);
        }
    }
    if (action === 'goto' && positional[0]) flags.url = positional[0];
    if (action === 'press' && positional[0] && !flags.key) flags.key = positional[0];
    if (action === 'wait' && positional[0] && !flags.ms) flags.ms = positional[0];
    await ensureDaemon();
    const result = await callDaemon({ op: action, ...flags });
    if (!result.ok) throw new Error(result.error || `${action} failed`);
    if (result.text) process.stdout.write(`${result.text}\n`);
    else process.stdout.write(`${JSON.stringify(result)}\n`);
}

async function daemon() {
    const { chromium } = await import('playwright');
    const home = resolveHome(true);
    const state = JSON.parse(fs.readFileSync(path.join(home, 'state.json'), 'utf8'));
    const browser = await chromium.launch({ headless: true });
    const context = await browser.newContext({
        viewport: { width: 1280, height: 800 },
        permissions: ['clipboard-read', 'clipboard-write'],
    });
    const page = await context.newPage();
    const memory = { setupKey: '', seedTriggers: [] };
    let chain = Promise.resolve();
    const socketPath = path.join(home, 'browser.sock');
    fs.rmSync(socketPath, { force: true });
    const server = net.createServer((socket) => {
        let buf = '';
        socket.on('data', (chunk) => {
            buf += chunk;
            const nl = buf.indexOf('\n');
            if (nl === -1) return;
            const line = buf.slice(0, nl);
            buf = '';
            chain = chain
                .then(() => act(page, state, memory, line))
                .then(
                    (result) => socket.end(`${JSON.stringify({ ok: true, ...result })}\n`),
                    (error) => socket.end(`${JSON.stringify({ ok: false, error: String(error.message || error) })}\n`),
                );
        });
    });
    await new Promise((resolve, reject) => {
        server.listen(socketPath, () => resolve());
        server.on('error', reject);
    });
    const stop = async () => {
        server.close();
        await browser.close().catch(() => {});
        process.exit(0);
    };
    process.on('SIGTERM', stop);
    process.on('SIGINT', stop);
    await new Promise(() => {});
}

async function act(page, state, memory, line) {
    const msg = JSON.parse(line);
    if (msg.op === 'goto') {
        const target = msg.url?.startsWith('http') ? msg.url : new URL(msg.url || '/', state.url).toString();
        const response = await page.goto(target, { waitUntil: 'networkidle' });
        const status = response?.status() ?? 0;
        const expected = msg['expect-status'] === undefined ? 0 : Number(msg['expect-status']);
        if (expected) {
            if (status !== expected) throw new Error(`goto ${msg.url} returned ${status}, expected ${expected}`);
        } else if (status < 200 || status >= 400) {
            throw new Error(`goto ${msg.url} returned ${status}`);
        }
        return { url: page.url(), status };
    }
    if (msg.op === 'wait') {
        const ms = Number(msg.ms);
        if (!Number.isFinite(ms) || ms < 0) throw new Error('wait needs --ms');
        await new Promise((resolve) => setTimeout(resolve, ms));
        return { url: page.url(), text: `waited ${ms}` };
    }
    if (msg.op === 'missing') {
        const locator = locate(page, msg);
        try {
            await locator.first().waitFor({ state: 'hidden', timeout: 8000 });
        } catch {
            throw new Error(`${msg.text || msg.name || msg.label} is still visible`);
        }
        return { url: page.url(), text: `missing ${msg.text || msg.name || msg.label}` };
    }
    if (msg.op === 'upload') {
        const locator = locate(page, msg);
        if (!msg.file) throw new Error('upload needs --file');
        const file = path.resolve(repo, msg.file);
        await locator.setInputFiles(file);
        return { url: page.url(), text: `uploaded ${msg.file}` };
    }
    if (msg.op === 'click' || msg.op === 'fill' || msg.op === 'see' || msg.op === 'select') {
        const locator = locate(page, msg);
        if (msg.op === 'click') {
            await locator.click();
            await page.waitForLoadState('networkidle');
            return { url: page.url() };
        }
        if (msg.op === 'fill') {
            const value = msg.totp ? currentTotp(memory.setupKey) : (msg.value ?? '');
            await locator.fill(value);
            return { url: page.url(), filled: msg.name };
        }
        if (msg.op === 'select') {
            if (!msg.option) throw new Error('select needs --option');
            await locator.selectOption({ label: msg.option });
            return { url: page.url(), selected: msg.option };
        }
        await locator.waitFor({ state: 'visible', timeout: 8000 });
        return { url: page.url(), text: `visible ${msg.text || `${msg.role} ${msg.name}`}` };
    }
    if (msg.op === 'press') {
        await page.keyboard.press(msg.key);
        await page.waitForLoadState('networkidle');
        return { url: page.url() };
    }
    if (msg.op === 'text') {
        const text = await page.locator('main').innerText();
        return { url: page.url(), text };
    }
    if (msg.op === 'open-verification-link') {
        const log = fs.readFileSync(state.log, 'utf8');
        const matches = [...log.matchAll(/https?:\/\/[^"\\\s]+\/email\/verify\/[^"\\\s]+/g)];
        if (matches.length === 0) throw new Error('no verification link in the server log');
        const target = matches.at(-1)[0];
        const response = await page.goto(target, { waitUntil: 'networkidle' });
        const status = response?.status() ?? 0;
        if (status < 200 || status >= 400) throw new Error(`verification link returned ${status}`);
        return { url: page.url(), status, text: target };
    }
    if (msg.op === 'open-reset-link') {
        const log = fs.readFileSync(state.log, 'utf8');
        const matches = [...log.matchAll(/https?:\/\/[^"\\\s]+\/reset-password\/[^"\\\s]+/g)];
        if (matches.length === 0) throw new Error('no reset link in the server log');
        const target = matches.at(-1)[0];
        const response = await page.goto(target, { waitUntil: 'networkidle' });
        const status = response?.status() ?? 0;
        if (status < 200 || status >= 400) throw new Error(`reset link returned ${status}`);
        return { url: page.url(), status, text: target };
    }
    if (msg.op === 'open-invitation-link') {
        const log = fs.readFileSync(state.log, 'utf8');
        const matches = [...log.matchAll(/https?:\/\/[^"\\\s]+\/team-invitations\/[^"\\\s]+/g)];
        if (matches.length === 0) throw new Error('no invitation link in the server log');
        const target = matches.at(-1)[0];
        const response = await page.goto(target, { waitUntil: 'networkidle' });
        const status = response?.status() ?? 0;
        if (status < 200 || status >= 400) throw new Error(`invitation link returned ${status}`);
        return { url: page.url(), status, text: target };
    }
    if (msg.op === 'see-seed-triggers' || msg.op === 'see-seed-triggers-replaced') {
        const text = await page.locator('main').innerText();
        const found = [
            ...new Set([...text.matchAll(/\b[a-f0-9]+@seed\.example\.com\b/gi)].map((match) => match[0].toLowerCase())),
        ];
        if (found.length !== 4) throw new Error(`expected 4 trigger addresses on the page, found ${found.length}`);
        if (msg.op === 'see-seed-triggers-replaced') {
            if (memory.seedTriggers.length !== 4)
                throw new Error('remember the trigger addresses before checking the rotation');
            const leftover = found.filter((address) => memory.seedTriggers.includes(address));
            if (leftover.length > 0) throw new Error(`rotation left ${leftover.join(', ')} on the page`);
        }
        memory.seedTriggers = found;
        return { url: page.url(), text: found.join('\n') };
    }
    if (msg.op === 'check-seed-csv') {
        const file = outputPath(msg.path);
        const rows = fs.readFileSync(file, 'utf8').trim().split(/\r?\n/);
        if (rows[0] !== 'address,kind,provider') throw new Error('seed CSV header is wrong');
        const triggers = rows
            .slice(1)
            .filter((row) => row.endsWith(',trigger,'))
            .map((row) => row.split(',')[0].toLowerCase());
        if (triggers.length !== 4 || triggers.some((address) => !/^[a-f0-9]+@seed\.example\.com$/.test(address))) {
            throw new Error('seed CSV does not list four trigger addresses');
        }
        if (memory.seedTriggers.length === 4 && triggers.some((address) => !memory.seedTriggers.includes(address))) {
            throw new Error('seed CSV trigger addresses do not match the page');
        }
        return { url: page.url(), text: triggers.join('\n') };
    }
    if (msg.op === 'see-recovery-codes') {
        const text = await page.locator('main').innerText();
        const found = [
            ...new Set([...text.matchAll(/\b[a-z0-9]{5}-[a-z0-9]{5}\b/gi)].map((match) => match[0].toLowerCase())),
        ];
        if (found.length !== 8) throw new Error(`expected 8 recovery codes on the page, found ${found.length}`);
        return { url: page.url(), text: found.join('\n') };
    }
    if (msg.op === 'remember-setup-key') {
        const text = await page.locator('main').innerText();
        const match = text.match(/setup key:\s*([A-Z2-7]+)/i);
        if (!match) throw new Error('the setup key is not on this page');
        memory.setupKey = match[1].toUpperCase();
        return { url: page.url(), text: 'remembered setup key' };
    }
    if (msg.op === 'url') return { url: page.url(), text: page.url() };
    if (msg.op === 'download') {
        const dest = outputPath(msg.path);
        fs.mkdirSync(path.dirname(dest), { recursive: true });
        const locator = locate(page, msg);
        const downloadPromise = page.waitForEvent('download');
        await locator.click();
        const download = await downloadPromise;
        await download.saveAs(dest);
        return { url: page.url(), text: `${dest}\n${download.suggestedFilename()}` };
    }
    if (msg.op === 'snapshot') {
        const dest = outputPath(msg.path);
        fs.mkdirSync(path.dirname(dest), { recursive: true });
        const aria = await page.locator('body').ariaSnapshot();
        fs.writeFileSync(dest, aria.endsWith('\n') ? aria : `${aria}\n`);
        return { url: page.url(), text: dest };
    }
    if (msg.op === 'screenshot') {
        const dest = outputPath(msg.path);
        fs.mkdirSync(path.dirname(dest), { recursive: true });
        await page.evaluate(() => {
            for (const el of document.querySelectorAll('*')) {
                const style = getComputedStyle(el);
                if (
                    style.overflowY === 'auto' ||
                    style.overflowY === 'scroll' ||
                    style.height === `${window.innerHeight}px`
                ) {
                    el.style.overflow = 'visible';
                    el.style.height = 'auto';
                    el.style.maxHeight = 'none';
                }
            }
            document.documentElement.style.height = 'auto';
            document.body.style.height = 'auto';
        });
        await page.screenshot({ path: dest, fullPage: true });
        return { url: page.url(), text: dest };
    }
    throw new Error(`unknown browser command ${msg.op}`);
}

function currentTotp(secret) {
    if (!secret) throw new Error('remember the setup key before filling a two-factor code');
    const key = decodeBase32(secret);
    const counter = Math.floor(Date.now() / 1000 / 30);
    const buf = Buffer.alloc(8);
    buf.writeUInt32BE(Math.floor(counter / 0x100000000), 0);
    buf.writeUInt32BE(counter >>> 0, 4);
    const hmac = crypto.createHmac('sha1', key).update(buf).digest();
    const offset = hmac[hmac.length - 1] & 0xf;
    const code = ((hmac[offset] & 0x7f) << 24) | (hmac[offset + 1] << 16) | (hmac[offset + 2] << 8) | hmac[offset + 3];
    return String(code % 1_000_000).padStart(6, '0');
}

function decodeBase32(input) {
    const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
    const cleaned = input.replace(/=+$/g, '').toUpperCase();
    let bits = '';
    for (const ch of cleaned) {
        const index = alphabet.indexOf(ch);
        if (index === -1) throw new Error('the setup key is not valid base32');
        bits += index.toString(2).padStart(5, '0');
    }
    const bytes = [];
    for (let i = 0; i + 8 <= bits.length; i += 8) {
        bytes.push(parseInt(bits.slice(i, i + 8), 2));
    }
    return Buffer.from(bytes);
}

function locate(page, msg) {
    let root = page;
    if (msg['within-role']) {
        root = page.getByRole(msg['within-role'], {
            name: msg['within-name'],
            exact: Boolean(msg['within-name']),
        });
    }
    if (msg.text) return root.getByText(msg.text, { exact: msg.contains !== 'true' }).filter({ visible: true });
    if (msg.label) return root.getByLabel(msg.label, { exact: true }).filter({ visible: true });
    if (!msg.role || !msg.name) throw new Error(`${msg.op} needs --role and --name, --label, or --text`);
    return root.getByRole(msg.role, { name: msg.name, exact: true }).filter({ visible: true });
}

async function ensureDaemon() {
    const state = loadState();
    const socketPath = path.join(path.dirname(stateFile()), 'browser.sock');
    if (state.browserPid && alive(state.browserPid) && fs.existsSync(socketPath)) return;
    const logFd = fs.openSync(path.join(path.dirname(stateFile()), 'browser.log'), 'a');
    const child = spawn(process.execPath, [path.join(scriptDir, 'control-open-deliverability.mjs'), 'daemon'], {
        cwd: repo,
        env: { ...process.env, OD_VERIFY_HOME: path.dirname(stateFile()) },
        detached: true,
        stdio: ['ignore', logFd, logFd],
    });
    child.unref();
    fs.closeSync(logFd);
    state.browserPid = child.pid;
    writeState(path.dirname(stateFile()), state);
    const deadline = Date.now() + 30000;
    while (Date.now() < deadline) {
        if (fs.existsSync(socketPath)) {
            try {
                await callDaemon({ op: 'url' });
                return;
            } catch {
                // socket is up before the page exists; url still answers once the daemon listens
            }
        }
        if (!alive(child.pid)) {
            throw new Error(`browser daemon exited. See ${path.join(path.dirname(stateFile()), 'browser.log')}`);
        }
        await sleep(200);
    }
    throw new Error('browser daemon did not open its socket');
}

function callDaemon(message) {
    const socketPath = path.join(path.dirname(stateFile()), 'browser.sock');
    return new Promise((resolve, reject) => {
        const socket = net.createConnection(socketPath);
        let buf = '';
        const fail = (error) => {
            socket.destroy();
            reject(error);
        };
        socket.on('connect', () => socket.write(`${JSON.stringify(message)}\n`));
        socket.on('data', (chunk) => {
            buf += chunk;
            const nl = buf.indexOf('\n');
            if (nl === -1) return;
            try {
                resolve(JSON.parse(buf.slice(0, nl)));
            } catch (error) {
                fail(error);
                return;
            }
            socket.end();
        });
        socket.setTimeout(120000, () => fail(new Error('browser command timed out')));
        socket.on('error', fail);
    });
}

function stateFile() {
    return path.join(resolveHome(true), 'state.json');
}

function loadState() {
    return JSON.parse(fs.readFileSync(stateFile(), 'utf8'));
}

function writeState(home, state) {
    fs.writeFileSync(path.join(home, 'state.json'), `${JSON.stringify(state, null, 2)}\n`);
}

function resolveHome(required) {
    if (process.env.OD_VERIFY_HOME) return process.env.OD_VERIFY_HOME;
    const home = readLatestPath();
    if (!home && required) throw new Error('no verification instance. Run launch first.');
    return home;
}

function readLatestPath() {
    const file = path.join(runsRoot, 'latest');
    if (!fs.existsSync(file)) return null;
    const home = fs.readFileSync(file, 'utf8').trim();
    return home || null;
}

function readLatest() {
    const home = readLatestPath();
    if (!home || !fs.existsSync(path.join(home, 'state.json'))) return null;
    return JSON.parse(fs.readFileSync(path.join(home, 'state.json'), 'utf8'));
}

function clearLatest(home) {
    const file = path.join(runsRoot, 'latest');
    if (!fs.existsSync(file)) return;
    if (fs.readFileSync(file, 'utf8').trim() === home) fs.rmSync(file, { force: true });
}

function serverEnv(url, port, database, nameserver) {
    const key = runGo(['key:generate', '--show'], { ...process.env, APP_ENV: 'local' })
        .trim()
        .split('\n')
        .at(-1);
    return {
        ...process.env,
        APP_NAME: 'Open Deliverability',
        APP_ENV: 'local',
        APP_DEBUG: 'true',
        APP_KEY: key,
        APP_URL: url,
        SERVER_HOST: '127.0.0.1',
        SERVER_PORT: String(port),
        DATABASE_URL: `sqlite:${database}`,
        SESSION_DRIVER: 'database',
        CACHE_STORE: 'database',
        QUEUE_CONNECTION: 'sync',
        LOG_CHANNEL: 'stderr',
        INERTIA_SSR: 'false',
        SEED_TRIGGER_DOMAIN: 'seed.example.com',
        DNSBL_NAMESERVER: nameserver,
    };
}

function runGo(args, env) {
    const result = spawnSync('go', ['run', '.', ...args], {
        cwd: repo,
        env,
        encoding: 'utf8',
        timeout: 180000,
    });
    if (result.error) throw new Error(result.error.message);
    if (result.status !== 0) {
        throw new Error(`go run . ${args.join(' ')} failed\n${result.stdout ?? ''}\n${result.stderr ?? ''}`);
    }
    return result.stdout ?? '';
}

async function ensureAssets() {
    const hotPath = path.join(repo, 'public/hot');
    if (fs.existsSync(hotPath)) {
        const hot = fs.readFileSync(hotPath, 'utf8').trim();
        if (!hot) {
            throw new Error(
                'public/hot is empty. Launch will not delete it. Start Vite or remove the stale file yourself.',
            );
        }
        try {
            const response = await fetch(hot, { signal: AbortSignal.timeout(3000) });
            if (!response.ok && response.status !== 404) {
                throw new Error(`status ${response.status}`);
            }
        } catch (error) {
            throw new Error(
                `public/hot points at ${hot}, which is not answering (${error.message}). Launch will not delete that file or start a second Vite.`,
            );
        }
        return { mode: 'hot' };
    }
    const manifest = path.join(repo, 'public/build/manifest.json');
    if (!fs.existsSync(manifest)) {
        process.stderr.write('building frontend assets with pnpm run build\n');
        const result = spawnSync('pnpm', ['run', 'build'], {
            cwd: repo,
            encoding: 'utf8',
            timeout: 300000,
        });
        if (result.status !== 0) {
            throw new Error(`pnpm run build failed\n${result.stdout ?? ''}\n${result.stderr ?? ''}`);
        }
        if (!fs.existsSync(manifest)) throw new Error('pnpm run build did not write public/build/manifest.json');
    }
    return { mode: 'build' };
}

async function waitReady(state) {
    const deadline = Date.now() + 180000;
    let last = 'the server has not answered yet';
    while (Date.now() < deadline) {
        if (!alive(state.pid)) {
            throw new Error(`server exited before it was ready\n${tail(state.log)}`);
        }
        try {
            const login = await fetchText(`${state.url}/login`);
            if (login.status === 200 && login.body.includes('Auth/Login')) {
                const asset = assetPath(login.body);
                if (!asset) {
                    last = 'login page has no frontend script';
                } else {
                    const script = await fetchText(new URL(asset, state.url).toString());
                    if (script.status === 200) return;
                    last = `${asset} returned ${script.status}`;
                }
            } else {
                last = `GET /login returned ${login.status}`;
            }
        } catch (error) {
            last = error.message;
        }
        await sleep(500);
    }
    throw new Error(`server was not usable at ${state.url}: ${last}\n${tail(state.log)}`);
}

function assetPath(html) {
    const sources = [...html.matchAll(/\b(?:src|href)="([^"]+)"/g)].map((match) => match[1]);
    const local = sources.filter((src) => src.startsWith('/'));
    return (
        local.find((src) => /app[^/]*\.(?:js|tsx)$/.test(src)) ||
        local.find((src) => src.startsWith('/@vite/') || src.startsWith('/build/') || src.startsWith('/resources/')) ||
        ''
    );
}

async function fetchText(url) {
    const response = await fetch(url, { signal: AbortSignal.timeout(5000) });
    return { status: response.status, body: await response.text() };
}

function freePort() {
    return new Promise((resolve, reject) => {
        const server = net.createServer();
        server.listen(0, '127.0.0.1', () => {
            const address = server.address();
            const port = typeof address === 'object' && address ? address.port : 0;
            server.close(() => resolve(port));
        });
        server.on('error', reject);
    });
}

function listeningInodes(port) {
    const hexPort = port.toString(16).toUpperCase().padStart(4, '0');
    const inodes = [];
    for (const file of ['/proc/net/tcp', '/proc/net/tcp6']) {
        let text = '';
        try {
            text = fs.readFileSync(file, 'utf8');
        } catch {
            continue;
        }
        for (const line of text.split('\n').slice(1)) {
            const parts = line.trim().split(/\s+/);
            if (parts.length < 10 || parts[3] !== '0A') continue;
            const localPort = parts[1].split(':')[1] || '';
            if (localPort.toUpperCase() === hexPort) inodes.push(parts[9]);
        }
    }
    return inodes;
}

function ownsInode(pid, inodes) {
    const want = new Set(inodes);
    for (const current of processTree(pid)) {
        let fds = [];
        try {
            fds = fs.readdirSync(`/proc/${current}/fd`);
        } catch {
            continue;
        }
        for (const fd of fds) {
            try {
                const target = fs.readlinkSync(`/proc/${current}/fd/${fd}`);
                const match = target.match(/^socket:\[(\d+)\]$/);
                if (match && want.has(match[1])) return true;
            } catch {
                // fd closed while we looked
            }
        }
    }
    return false;
}

function processTree(pid) {
    const children = new Map();
    for (const entry of fs.readdirSync('/proc')) {
        if (!/^\d+$/.test(entry)) continue;
        let status = '';
        try {
            status = fs.readFileSync(`/proc/${entry}/status`, 'utf8');
        } catch {
            continue;
        }
        const parent = Number(status.match(/^PPid:\s+(\d+)/m)?.[1] ?? 0);
        const list = children.get(parent) ?? [];
        list.push(Number(entry));
        children.set(parent, list);
    }
    const stack = [pid];
    const seen = new Set();
    while (stack.length > 0) {
        const current = stack.pop();
        if (!current || seen.has(current)) continue;
        seen.add(current);
        for (const child of children.get(current) ?? []) stack.push(child);
    }
    return seen;
}

function alive(pid) {
    if (!pid) return false;
    try {
        process.kill(pid, 0);
        return true;
    } catch {
        return false;
    }
}

function killTree(pid) {
    try {
        process.kill(-pid, 'SIGTERM');
    } catch {
        try {
            process.kill(pid, 'SIGTERM');
        } catch {
            // already gone
        }
    }
}

function revision() {
    const result = spawnSync('git', ['rev-parse', '--short', 'HEAD'], { cwd: repo, encoding: 'utf8' });
    return result.status === 0 ? result.stdout.trim() : 'unknown';
}

function outputPath(file) {
    if (!file) throw new Error('a --path is required');
    const dest = path.resolve(repo, file);
    const relative = path.relative(artifactsRoot, dest);
    if (relative.startsWith('..') || path.isAbsolute(relative)) {
        throw new Error(`proof files must be written under ${artifactsRoot}`);
    }
    return dest;
}

function tail(file) {
    try {
        const lines = fs.readFileSync(file, 'utf8').trim().split('\n');
        return lines.slice(-40).join('\n');
    } catch {
        return '';
    }
}

function parseFlags(argv) {
    const flags = {};
    for (let i = 0; i < argv.length; i += 1) {
        const token = argv[i];
        if (!token.startsWith('--')) throw new Error(`unexpected argument ${token}`);
        const key = token.slice(2);
        const value = argv[i + 1];
        if (value === undefined || value.startsWith('--')) throw new Error(`${token} needs a value`);
        flags[key] = value;
        i += 1;
    }
    return flags;
}

async function startDnsStub(home) {
    const logFd = fs.openSync(path.join(home, 'dns.log'), 'a');
    const child = spawn(process.execPath, [path.join(scriptDir, 'control-open-deliverability.mjs'), 'dns-stub', home], {
        cwd: repo,
        detached: true,
        stdio: ['ignore', logFd, logFd],
    });
    child.unref();
    fs.closeSync(logFd);
    if (!child.pid) throw new Error('the DNS stub did not start');
    const ready = path.join(home, 'dns.json');
    const deadline = Date.now() + 10000;
    while (Date.now() < deadline) {
        if (fs.existsSync(ready)) {
            const dns = JSON.parse(fs.readFileSync(ready, 'utf8'));
            return { pid: child.pid, port: dns.port, nameserver: `127.0.0.1:${dns.port}` };
        }
        if (!alive(child.pid)) {
            throw new Error(`DNS stub exited. See ${path.join(home, 'dns.log')}`);
        }
        await sleep(50);
    }
    killTree(child.pid);
    throw new Error('DNS stub did not become ready');
}

async function dnsStub(home) {
    if (!home) throw new Error('dns-stub needs the run directory');
    const socket = dgram.createSocket('udp4');
    socket.on('message', (msg, rinfo) => {
        const reply = answerDns(msg);
        if (reply) socket.send(reply, rinfo.port, rinfo.address);
    });
    await new Promise((resolve, reject) => {
        socket.once('error', reject);
        socket.bind(0, '127.0.0.1', () => resolve());
    });
    fs.writeFileSync(
        path.join(home, 'dns.json'),
        `${JSON.stringify({ pid: process.pid, port: socket.address().port })}\n`,
    );
    await new Promise(() => {});
}

function answerDns(query) {
    if (query.length < 12) return null;
    const parsed = readDnsName(query, 12);
    if (!parsed) return null;
    const listed = parsed.name.toLowerCase() === '10.113.0.203.zen.spamhaus.org';
    const reply = Buffer.alloc(512);
    query.copy(reply, 0, 0, 2);
    reply[2] = 0x81;
    reply[3] = listed ? 0x80 : 0x83;
    query.copy(reply, 4, 4, 6);
    reply.writeUInt16BE(listed ? 1 : 0, 6);
    reply.writeUInt16BE(0, 8);
    reply.writeUInt16BE(0, 10);
    const questionEnd = parsed.offset + 4;
    if (questionEnd > query.length) return null;
    query.copy(reply, 12, 12, questionEnd);
    if (!listed) return reply.subarray(0, questionEnd);
    let offset = questionEnd;
    reply[offset++] = 0xc0;
    reply[offset++] = 0x0c;
    reply.writeUInt16BE(1, offset);
    offset += 2;
    reply.writeUInt16BE(1, offset);
    offset += 2;
    reply.writeUInt32BE(60, offset);
    offset += 4;
    reply.writeUInt16BE(4, offset);
    offset += 2;
    reply[offset++] = 127;
    reply[offset++] = 0;
    reply[offset++] = 0;
    reply[offset++] = 2;
    return reply.subarray(0, offset);
}

function readDnsName(packet, start) {
    const labels = [];
    let offset = start;
    while (offset < packet.length) {
        const size = packet[offset];
        offset += 1;
        if (size === 0) return { name: labels.join('.'), offset };
        if (offset + size > packet.length) return null;
        labels.push(packet.subarray(offset, offset + size).toString('ascii'));
        offset += size;
    }
    return null;
}

async function drive() {
    const helper = path.join(scriptDir, 'control-open-deliverability');
    const features = mappedFeatures();
    if (features.length === 0) throw new Error('the feature map has no recipes');
    for (const feature of features) {
        process.stderr.write(`driving ${feature.id}\n`);
        await cleanup();
        await launch();
        await doctor();
        for (const command of feature.commands) {
            process.stderr.write(`${command}\n`);
            const args = splitCommand(command);
            if (args[0] !== helper && !args[0].endsWith('/control-open-deliverability')) {
                throw new Error(`recipe command is not the verification helper: ${command}`);
            }
            const result = spawnSync(helper, args.slice(1), {
                cwd: repo,
                encoding: 'utf8',
                stdio: 'inherit',
                timeout: 180000,
            });
            if (result.status !== 0) {
                await cleanup();
                throw new Error(`${feature.id} failed: ${command}`);
            }
        }
    }
    await cleanup();
}

function mappedFeatures() {
    const dir = path.join(repo, '.cursor/skills/verify-open-deliverability/features');
    const readme = fs.readFileSync(path.join(dir, 'README.md'), 'utf8');
    const files = [...readme.matchAll(/\]\(\.\/([^)]+\.md)\)/g)].map((match) => match[1]);
    return files.map((file) => {
        const body = fs.readFileSync(path.join(dir, file), 'utf8');
        const start = body.indexOf('## Driving it with control-open-deliverability');
        const end = body.indexOf('## Gotchas');
        const section = start === -1 ? '' : body.slice(start, end === -1 ? undefined : end);
        const commands = [
            ...section.matchAll(
                /`(\.cursor\/skills\/verify-open-deliverability\/bin\/control-open-deliverability [^`]+)`/g,
            ),
        ].map((match) => match[1]);
        return { id: file.replace(/\.md$/, ''), commands };
    });
}

function splitCommand(command) {
    const args = [];
    let current = '';
    let quote = null;
    for (const ch of command) {
        if (quote) {
            if (ch === quote) quote = null;
            else current += ch;
            continue;
        }
        if (ch === '"' || ch === "'") {
            quote = ch;
            continue;
        }
        if (ch === ' ') {
            if (current) args.push(current);
            current = '';
            continue;
        }
        current += ch;
    }
    if (current) args.push(current);
    return args;
}

function sleep(ms) {
    return new Promise((resolve) => setTimeout(resolve, ms));
}
