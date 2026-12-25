#!/usr/bin/env node
// 本机 we-local <-> 浏览器端（wasm SDK + Playwright）端到端测试。
// 自动构建并启动临时 salt-linker、we-local、测试上游与浏览器页面，
// 依次验证 relay_only / direct_only / auto 下的双向服务暴露与大文件传输。
import { spawn, execFileSync } from 'node:child_process';
import { randomBytes, generateKeyPairSync, createHash } from 'node:crypto';
import fs from 'node:fs';
import http from 'node:http';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');
const weLocalRepo = path.resolve(process.env.WE_LOCAL_REPO || path.join(repoRoot, '..', 'we-local'));
const saltLinkerBin = path.resolve(
  process.env.SALT_LINKER_BIN || path.join(repoRoot, '..', 'salt-linker', 'salt-linker')
);
const sizeMB = Number(process.env.WE_E2E_SIZE_MB || '100');
const sizeBytes = sizeMB * 1024 * 1024;
const modes = (process.env.WE_E2E_MODES || 'relay_only,direct_only,auto')
  .split(',')
  .map((s) => s.trim())
  .filter(Boolean);
const skipBuild = process.env.WE_E2E_SKIP_BUILD === '1';
const hostPort = Number(process.env.WE_E2E_PORT || '7799');

const adminHost = `we-net.localhost:${hostPort}`;
const homeHost = `we.localhost:${hostPort}`;

const log = (...args) => console.log('[e2e-browser]', ...args);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function run(cmd, args, opts = {}) {
  return execFileSync(cmd, args, { encoding: 'utf8', stdio: 'pipe', ...opts });
}

function getFreePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.once('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const port = srv.address().port;
      srv.close(() => resolve(port));
    });
  });
}

function isPortFree(port) {
  return new Promise((resolve) => {
    const srv = net.createServer();
    srv.once('error', () => resolve(false));
    srv.listen(port, '127.0.0.1', () => srv.close(() => resolve(true)));
  });
}

function httpRequest({ port, path: urlPath = '/', method = 'GET', headers = {}, body, timeoutMs = 30000 }) {
  return new Promise((resolve, reject) => {
    const req = http.request(
      {
        host: '127.0.0.1',
        port,
        path: urlPath,
        method,
        headers,
        timeout: timeoutMs,
      },
      (res) => {
        const chunks = [];
        res.on('data', (c) => chunks.push(c));
        res.on('end', () => {
          const buf = Buffer.concat(chunks);
          resolve({ status: res.statusCode, headers: res.headers, body: buf, text: buf.toString('utf8') });
        });
      }
    );
    req.on('timeout', () => req.destroy(new Error(`request timeout: ${method} ${urlPath}`)));
    req.on('error', reject);
    if (body !== undefined) req.write(body);
    req.end();
  });
}

async function apiJSON(port, urlPath, { method = 'GET', headers = {}, body, timeoutMs } = {}) {
  const res = await httpRequest({
    port,
    path: urlPath,
    method,
    headers: {
      Accept: 'application/json',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
      ...headers,
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
    timeoutMs,
  });
  let data = null;
  try {
    data = res.text ? JSON.parse(res.text) : null;
  } catch {
    data = null;
  }
  return { ...res, data };
}

function tailFile(file, lines = 60) {
  try {
    const text = fs.readFileSync(file, 'utf8');
    return text.split('\n').slice(-lines).join('\n');
  } catch {
    return '';
  }
}

function startProcess(name, command, args, opts = {}) {
  const logPath = path.join(opts.logDir, `${name}.log`);
  const fd = fs.openSync(logPath, 'a');
  const child = spawn(command, args, {
    cwd: opts.cwd,
    env: opts.env || process.env,
    stdio: ['ignore', fd, fd],
  });
  const done = new Promise((resolve) => {
    child.on('exit', (code, signal) => resolve({ code, signal }));
  });
  const stop = async () => {
    if (child.exitCode === null && child.signalCode === null) {
      child.kill('SIGTERM');
      const timer = setTimeout(() => {
        if (child.exitCode === null) child.kill('SIGKILL');
      }, 3000);
      await Promise.race([done, sleep(3500)]);
      clearTimeout(timer);
    }
    try {
      fs.closeSync(fd);
    } catch {}
  };
  return { name, child, logPath, done, stop };
}

async function waitFor(check, { timeoutMs = 30000, intervalMs = 200, describe = 'condition' } = {}) {
  const deadline = Date.now() + timeoutMs;
  let lastErr = null;
  while (Date.now() < deadline) {
    try {
      const value = await check();
      if (value) return value;
    } catch (err) {
      lastErr = err;
    }
    await sleep(intervalMs);
  }
  throw new Error(`timeout waiting for ${describe}${lastErr ? `: ${lastErr.message}` : ''}`);
}

function generateBrowserKeys() {
  const { publicKey, privateKey } = generateKeyPairSync('x25519');
  const pubJwk = publicKey.export({ format: 'jwk' });
  const privJwk = privateKey.export({ format: 'jwk' });
  return {
    publicKey: Buffer.from(pubJwk.x, 'base64url').toString('hex'),
    privateKey: Buffer.from(privJwk.d, 'base64url').toString('hex'),
  };
}

function writeBrowserAssets(wwwDir) {
  const wasmPath = path.join(wwwDir, 'welocal.wasm');
  run('go', ['build', '-o', wasmPath, './sdk/cmd/welocal-wasm'], {
    cwd: weLocalRepo,
    env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
  });
  const goroot = run('go', ['env', 'GOROOT']).trim();
  const wasmExec = [
    path.join(goroot, 'lib', 'wasm', 'wasm_exec.js'),
    path.join(goroot, 'misc', 'wasm', 'wasm_exec.js'),
  ].find((p) => fs.existsSync(p));
  if (!wasmExec) throw new Error(`wasm_exec.js not found under ${goroot}`);
  fs.copyFileSync(wasmExec, path.join(wwwDir, 'wasm_exec.js'));
  fs.copyFileSync(path.join(weLocalRepo, 'sdk', 'js', 'index.js'), path.join(wwwDir, 'index.js'));

  const html = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>we-local browser e2e</title></head>
<body>
<script type="module">
import { create } from './index.js';
let node = null;
const hex = (buf) => Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('');
window.__open = async (cfg) => {
  if (node) { await node.close(); node = null; }
  if (cfg.device) {
    cfg.device.services = {
      home: async () => new Response(JSON.stringify({ name: 'browser-wasm', from: 'browser' }), {
        status: 200,
        headers: { 'content-type': 'application/json', 'x-from': 'browser-wasm' },
      }),
      js: async (req) => new Response('js:' + req.method + ':' + new URL(req.url).pathname + ':' + (await req.text()), {
        status: 201,
        headers: { 'x-js': 'yes' },
      }),
    };
  }
  node = await create(cfg);
  return true;
};
window.__close = async () => {
  if (node) { await node.close(); node = null; }
  return true;
};
window.__fetchText = async (url, init, timeoutMs = 15000) => {
  const call = (async () => {
    const res = await node.fetch(url, init);
    const text = await res.text();
    return { status: res.status, text };
  })();
  return await Promise.race([
    call,
    new Promise((_, reject) => setTimeout(() => reject(new Error('fetch timeout')), timeoutMs)),
  ]);
};
window.__fetchSha = async (url) => {
  const started = performance.now();
  const res = await node.fetch(url);
  const ab = await res.arrayBuffer();
  const digest = await crypto.subtle.digest('SHA-256', ab);
  return {
    status: res.status,
    bytes: ab.byteLength,
    sha256: hex(digest),
    elapsedMs: Math.round(performance.now() - started),
  };
};
window.__ready = true;
</script>
</body>
</html>
`;
  fs.writeFileSync(path.join(wwwDir, 'index.html'), html);
}

function startStaticServer(rootDir) {
  const mime = {
    '.html': 'text/html; charset=utf-8',
    '.js': 'text/javascript',
    '.wasm': 'application/wasm',
  };
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent((req.url || '/').split('?')[0]);
    let name = urlPath === '/' ? 'index.html' : urlPath.replace(/^\/+/, '');
    if (name.includes('..')) {
      res.writeHead(400);
      res.end('bad path');
      return;
    }
    const file = path.join(rootDir, name);
    fs.readFile(file, (err, data) => {
      if (err) {
        res.writeHead(404);
        res.end('not found');
        return;
      }
      res.writeHead(200, { 'Content-Type': mime[path.extname(name)] || 'application/octet-stream' });
      res.end(data);
    });
  });
  return new Promise((resolve) => {
    server.listen(0, '127.0.0.1', () => resolve({ server, port: server.address().port }));
  });
}

function startUpstreamServer(sizeBytes) {
  const big = randomBytes(sizeBytes);
  const bigSha = createHash('sha256').update(big).digest('hex');
  const hello = `hello via browser tunnel ${Date.now()}\n`;
  const server = http.createServer((req, res) => {
    const urlPath = (req.url || '/').split('?')[0];
    if (urlPath === '/hello.txt') {
      res.writeHead(200, { 'Content-Type': 'text/plain', 'Content-Length': Buffer.byteLength(hello) });
      res.end(hello);
      return;
    }
    if (urlPath === '/big.bin') {
      res.writeHead(200, { 'Content-Type': 'application/octet-stream', 'Content-Length': big.length });
      if (req.method === 'HEAD') res.end();
      else res.end(big);
      return;
    }
    res.writeHead(404);
    res.end('not found');
  });
  return new Promise((resolve) => {
    server.listen(0, '127.0.0.1', () =>
      resolve({ server, port: server.address().port, bigSha, hello })
    );
  });
}

function measureHost(pid, saltPort) {
  let linkBytes = 0;
  let udpSockets = 0;
  try {
    const tcp = run('ss', ['-tnpi']);
    const lines = tcp.split('\n');
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i];
      if (!line.includes('ESTAB') || !line.includes(`pid=${pid}`)) continue;
      if (!line.includes(`:${saltPort}`)) continue;
      const stats = lines[i + 1] || '';
      const sent = /bytes_sent:(\d+)/.exec(stats);
      const recv = /bytes_received:(\d+)/.exec(stats);
      if (sent) linkBytes += Number(sent[1]);
      if (recv) linkBytes += Number(recv[1]);
    }
  } catch {}
  try {
    const udp = run('ss', ['-unap']);
    for (const line of udp.split('\n')) {
      if (!line.includes(`pid=${pid}`)) continue;
      if (line.includes(':5353 ')) continue;
      udpSockets += 1;
    }
  } catch {}
  return { pid, linkBytes, udpSockets };
}

async function loadPlaywright() {
  const candidates = [
    process.env.PLAYWRIGHT_MODULE,
    path.join(weLocalRepo, 'browser', 'e2e', 'node_modules', 'playwright', 'index.mjs'),
  ].filter(Boolean);
  for (const candidate of candidates) {
    try {
      if (candidate.startsWith('/') || candidate.startsWith('.')) {
        return await import(pathToFileURL(path.resolve(candidate)).href);
      }
      return await import(candidate);
    } catch {}
  }
  return await import('playwright');
}

async function main() {
  if (!fs.existsSync(saltLinkerBin)) {
    throw new Error(`salt-linker binary not found: ${saltLinkerBin}`);
  }
  if (!(await isPortFree(hostPort))) {
    throw new Error(`端口 ${hostPort} 已被占用，请先停止本机 we-local`);
  }

  const workDir = fs.mkdtempSync(path.join(os.tmpdir(), 'we-e2e-'));
  const wwwDir = path.join(workDir, 'www');
  const runDir = path.join(workDir, 'we-local');
  const saltDir = path.join(workDir, 'salt-linker');
  const logDir = path.join(workDir, 'logs');
  for (const dir of [wwwDir, runDir, saltDir, logDir]) fs.mkdirSync(dir, { recursive: true });
  log(`workDir=${workDir}`);

  const processes = [];
  let upstream;
  let staticSrv;
  let browser;
  const modeResults = [];

  try {
    if (!skipBuild) {
      log('构建前端与桌面端...');
      run('pnpm', ['-C', 'web', 'build'], { cwd: repoRoot, stdio: 'inherit' });
      run('go', ['build', '-o', path.join(runDir, 'we-local'), '.'], { cwd: repoRoot });
    } else {
      log('跳过前端构建，直接编译桌面二进制...');
      run('go', ['build', '-o', path.join(runDir, 'we-local'), '.'], { cwd: repoRoot });
    }

    log('构建浏览器 wasm SDK 与页面资源...');
    writeBrowserAssets(wwwDir);
    const pageSrv = await startStaticServer(wwwDir);
    staticSrv = pageSrv.server;
    const pageURL = `http://127.0.0.1:${pageSrv.port}/index.html`;

    upstream = await startUpstreamServer(sizeBytes);
    log(`测试上游 127.0.0.1:${upstream.port}，大文件 ${sizeMB}MB sha256=${upstream.bigSha}`);

    // salt-linker
    const saltPort = await getFreePort();
    const saltEmail = 'e2e-admin@example.com';
    const saltPass = 'e2e-admin-pass-123';
    run(saltLinkerBin, ['superuser', 'create', saltEmail, saltPass, `--dir=${saltDir}`], { cwd: workDir });
    const saltProc = startProcess(
      'salt-linker',
      saltLinkerBin,
      ['serve', `--http=127.0.0.1:${saltPort}`, `--dir=${saltDir}`],
      { cwd: workDir, logDir }
    );
    processes.push(saltProc);
    await waitFor(
      async () => (await httpRequest({ port: saltPort, path: '/api/health', timeoutMs: 2000 })).status === 200,
      { timeoutMs: 30000, describe: 'salt-linker health' }
    );
    const saltAuth = await apiJSON(saltPort, '/api/collections/_superusers/auth-with-password', {
      method: 'POST',
      body: { identity: saltEmail, password: saltPass },
    });
    if (saltAuth.status !== 200) throw new Error(`salt-linker superuser auth failed: ${saltAuth.text}`);
    const saltToken = saltAuth.data.token;

    const saltUser = await apiJSON(saltPort, '/api/collections/users/records', {
      method: 'POST',
      headers: { Authorization: saltToken },
      body: { email: 'e2e-friend@example.com', password: 'password123', passwordConfirm: 'password123' },
    });
    if (saltUser.status !== 200) throw new Error(`salt-linker create user failed: ${saltUser.text}`);
    const saltUserID = saltUser.data.id;

    const createEndpoint = async (name) => {
      const dev = await apiJSON(saltPort, '/api/collections/devices/records', {
        method: 'POST',
        headers: { Authorization: saltToken },
        body: { user: saltUserID, name },
      });
      if (dev.status !== 200) throw new Error(`create device ${name} failed: ${dev.text}`);
      const epID = dev.data.endpoint;
      const ep = await apiJSON(saltPort, `/api/collections/endpoints/records/${epID}`, {
        headers: { Authorization: saltToken },
      });
      if (ep.status !== 200) throw new Error(`read endpoint ${epID} failed: ${ep.text}`);
      return {
        endpoint: epID,
        linkURL: `ws://127.0.0.1:${saltPort}/api/salt/link/${epID}/${ep.data.token}`,
        whipURL: `http://127.0.0.1:${saltPort}/api/salt/whip/${epID}`,
      };
    };
    const hostEp = await createEndpoint('host');
    const browserEp = await createEndpoint('browser');
    log(`salt-linker 127.0.0.1:${saltPort}，端点 host=${hostEp.endpoint} browser=${browserEp.endpoint}`);

    // we-local（隔离 XDG 目录与 pb_data）
    const weEnv = {
      ...process.env,
      XDG_CONFIG_HOME: path.join(runDir, 'config'),
      XDG_DATA_HOME: path.join(runDir, 'data'),
    };
    const weProc = startProcess('we-local', path.join(runDir, 'we-local'), [], {
      cwd: runDir,
      env: weEnv,
      logDir,
    });
    processes.push(weProc);
    await waitFor(
      async () => {
        if (weProc.child.exitCode !== null) throw new Error('we-local exited early');
        const res = await httpRequest({
          port: hostPort,
          path: '/.well-known/we-local.json',
          headers: { Host: homeHost },
          timeoutMs: 2000,
        });
        return res.status === 200;
      },
      { timeoutMs: 60000, describe: 'we-local well-known' }
    );
    await waitFor(
      async () =>
        (
          await httpRequest({
            port: hostPort,
            path: '/api/health',
            headers: { Host: adminHost },
            timeoutMs: 2000,
          })
        ).status === 200,
      { timeoutMs: 20000, describe: 'we-local API' }
    );
    const adminAuth = await apiJSON(hostPort, '/api/collections/_superusers/auth-with-password', {
      method: 'POST',
      headers: { Host: adminHost },
      body: { identity: 'admin@we-net.localhost', password: 'admin@we-net.localhost' },
    });
    if (adminAuth.status !== 200) {
      throw new Error(`we-local superuser auth failed: ${adminAuth.text}`);
    }
    const adminHeaders = { Host: adminHost, Authorization: adminAuth.data.token };
    log('we-local 已启动');

    // 设置本机名称
    const settingsList = await apiJSON(hostPort, "/api/collections/settings/records?filter=key='name'", {
      headers: adminHeaders,
    });
    const nameRec = settingsList.data?.items?.[0];
    if (!nameRec) throw new Error('settings.name record missing');
    await apiJSON(hostPort, `/api/collections/settings/records/${nameRec.id}`, {
      method: 'PATCH',
      headers: adminHeaders,
      body: { value: 'host' },
    });

    // 策略方案
    const profilesList = await apiJSON(hostPort, '/api/collections/profiles/records?perPage=200', {
      headers: adminHeaders,
    });
    const defaultProfile = profilesList.data?.items?.find((p) => p.is_default);
    if (!defaultProfile) throw new Error('default profile missing');
    const createProfile = async (name, directPolicy) => {
      const created = await apiJSON(hostPort, '/api/collections/profiles/records', {
        method: 'POST',
        headers: adminHeaders,
        body: { name, direct_policy: directPolicy },
      });
      if (created.status !== 200) throw new Error(`create profile ${directPolicy} failed: ${created.text}`);
      return created.data.id;
    };
    const profileIds = {
      auto: defaultProfile.id,
      relay_only: await createProfile('仅 WS 中继', 'relay_only'),
      direct_only: await createProfile('仅 WebRTC 直连', 'direct_only'),
    };

    // 本机服务 blog -> 测试上游
    const svc = await apiJSON(hostPort, '/api/collections/services/records', {
      method: 'POST',
      headers: adminHeaders,
      body: {
        name: 'blog',
        title: '测试博客',
        description: 'e2e browser',
        upstream: `127.0.0.1:${upstream.port}`,
        enabled: true,
      },
    });
    if (svc.status !== 200) throw new Error(`create service blog failed: ${svc.text}`);
    const servicesList = await apiJSON(hostPort, '/api/collections/services/records?perPage=200', {
      headers: adminHeaders,
    });
    const allServices = servicesList.data?.items ?? [];
    const homeService = allServices.find((item) => item.name === '@');
    const blogService = allServices.find((item) => item.name === 'blog');
    if (!homeService || !blogService) throw new Error('preset @ or blog service missing');
    const allowedServices = [homeService.id, blogService.id];
    for (const profileID of Object.values(profileIds)) {
      const patched = await apiJSON(hostPort, `/api/collections/profiles/records/${profileID}`, {
        method: 'PATCH',
        headers: adminHeaders,
        body: { allowed_services: allowedServices },
      });
      if (patched.status !== 200) {
        throw new Error(`allow services for profile ${profileID} failed: ${patched.text}`);
      }
    }
    await waitFor(
      async () => {
        const res = await httpRequest({
          port: hostPort,
          path: '/hello.txt',
          headers: { Host: `blog.we-net.localhost:${hostPort}` },
          timeoutMs: 2000,
        });
        return res.status === 200 && res.text === upstream.hello;
      },
      { timeoutMs: 15000, describe: 'blog service route' }
    );

    // 本机 linker（向 salt-linker 注册 host 设备端点）
    const linker = await apiJSON(hostPort, '/api/collections/linkers/records', {
      method: 'POST',
      headers: adminHeaders,
      body: { name: 'e2e', linker: hostEp.linkURL, whip: hostEp.whipURL },
    });
    if (linker.status !== 200) throw new Error(`create linker failed: ${linker.text}`);

    // 浏览器身份与好友关系
    const browserKeys = generateBrowserKeys();
    const psk = randomBytes(32).toString('hex');
    const friend = await apiJSON(hostPort, '/api/collections/friends/records', {
      method: 'POST',
      headers: adminHeaders,
      body: {
        alias: 'browser',
        display_name: '浏览器端',
        peer_public: browserKeys.publicKey,
        psk,
        whip_urls: [browserEp.whipURL],
        enabled: true,
      },
    });
    if (friend.status !== 200) throw new Error(`create friend browser failed: ${friend.text}`);
    const friendID = friend.data.id;
    const hostIdentityPublic = friend.data.identity_public;
    log(`已配置好友 browser=${friendID}`);

    // Playwright
    const { chromium } = await loadPlaywright();
    const executablePath = [
      process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE,
      '/usr/bin/google-chrome',
      '/usr/bin/chromium',
    ]
      .filter(Boolean)
      .find((p) => fs.existsSync(p));
    const launchOptions = {
      headless: true,
      args: [
        '--disable-features=WebRtcHideLocalIpsWithMdns',
        '--disable-dev-shm-usage',
        '--no-sandbox',
      ],
    };
    if (executablePath) launchOptions.executablePath = executablePath;
    browser = await chromium.launch(launchOptions);

    const browserConfig = (mode) => ({
      domain: 'we.localhost',
      profiles: {
        default: { direct: { policy: mode, includeLoopback: true } },
      },
      defaultProfile: 'default',
      peers: {
        host: {
          identity: { private: browserKeys.privateKey, public: browserKeys.publicKey },
          peerPublic: hostIdentityPublic,
          psk,
          whipURLs: [hostEp.whipURL],
          handshakeTimeout: 10000,
          reconnectMin: 200,
          reconnectMax: 1000,
        },
      },
      device: {
        linkURLs: [browserEp.linkURL],
        backoffMin: 200,
        backoffMax: 1000,
      },
    });

    for (const mode of modes) {
      if (!['relay_only', 'direct_only', 'auto'].includes(mode)) {
        throw new Error(`unknown mode: ${mode}`);
      }
      log(`---- 开始模式 ${mode} ----`);
      const profileID = profileIds[mode];
      const page = await browser.newPage();
      const pageLogs = [];
      page.on('console', (msg) => pageLogs.push(`[console.${msg.type()}] ${msg.text()}`));
      page.on('pageerror', (err) => pageLogs.push(`[pageerror] ${err.message}`));
      const result = { mode };
      try {
        await page.goto(pageURL, { waitUntil: 'domcontentloaded', timeout: 30000 });
        await page.waitForFunction(() => window.__ready === true, null, { timeout: 15000 });
        await page.evaluate((cfg) => window.__open(cfg), browserConfig(mode));
        await sleep(600);
        const reconnect = await apiJSON(hostPort, `/api/collections/friends/records/${friendID}`, {
          method: 'PATCH',
          headers: adminHeaders,
          body: { profile: profileID, do_action: 'reconnect' },
        });
        if (reconnect.status !== 200) throw new Error(`reconnect friend failed: ${reconnect.text}`);

        // 浏览器 -> 本机服务暴露
        await waitFor(
          async () => {
            const blog = await page.evaluate(() =>
              window.__fetchText('http://blog.host.we.localhost/hello.txt')
            );
            if (blog.status !== 200 || blog.text !== upstream.hello) return false;
            const home = await page.evaluate(() =>
              window.__fetchText('http://home.host.we.localhost/.well-known/we-local.json')
            );
            if (home.status !== 200) return false;
            const data = JSON.parse(home.text);
            return (
              data.v === 1 &&
              Array.isArray(data.services) &&
              data.services.some((s) => s.name === 'blog')
            );
          },
          { timeoutMs: 30000, describe: `${mode} browser->host service` }
        );
        result.browserToHost = true;

        // 本机 -> 浏览器服务暴露
        await waitFor(
          async () => {
            const js = await httpRequest({
              port: hostPort,
              path: '/hello?x=1',
              method: 'POST',
              headers: { Host: `js.browser.we.localhost:${hostPort}`, 'Content-Type': 'text/plain' },
              body: 'from-host',
              timeoutMs: 10000,
            });
            if (js.status !== 201 || js.text !== 'js:POST:/hello:from-host') return false;
            const home = await httpRequest({
              port: hostPort,
              path: '/',
              headers: { Host: `browser.we.localhost:${hostPort}` },
              timeoutMs: 10000,
            });
            return home.status === 200 && home.text.includes('browser-wasm');
          },
          { timeoutMs: 30000, describe: `${mode} host->browser service` }
        );
        result.hostToBrowser = true;

        if (mode !== 'relay_only') {
          await waitFor(async () => measureHost(weProc.child.pid, saltPort).udpSockets > 0, {
            timeoutMs: 20000,
            intervalMs: 300,
            describe: `${mode} direct upgrade`,
          });
        } else {
          await sleep(1000);
        }

        const before = measureHost(weProc.child.pid, saltPort);
        const big = await page.evaluate(() =>
          window.__fetchSha('http://blog.host.we.localhost/big.bin')
        );
        if (big.status !== 200 || big.bytes !== sizeBytes || big.sha256 !== upstream.bigSha) {
          throw new Error(
            `${mode} large file mismatch: got ${JSON.stringify(big)}, want bytes=${sizeBytes} sha=${upstream.bigSha}`
          );
        }
        const after = measureHost(weProc.child.pid, saltPort);
        const relayDelta = after.linkBytes - before.linkBytes;
        if (mode === 'relay_only') {
          if (after.udpSockets !== 0 || before.udpSockets !== 0) {
            throw new Error(
              `relay_only opened direct sockets: before=${before.udpSockets} after=${after.udpSockets}`
            );
          }
          if (relayDelta < sizeBytes) {
            throw new Error(`relay_only relay traffic too small: delta=${relayDelta}, want >= ${sizeBytes}`);
          }
        } else {
          if (before.udpSockets === 0 || after.udpSockets === 0) {
            throw new Error(`${mode} did not use WebRTC direct sockets`);
          }
          if (Math.abs(relayDelta) > 2 * 1024 * 1024) {
            throw new Error(`${mode} large transfer still went through relay: delta=${relayDelta}`);
          }
        }
        Object.assign(result, {
          ok: true,
          udpSockets: after.udpSockets,
          relayBytesDelta: relayDelta,
          largeFile: { bytes: big.bytes, sha256: big.sha256, elapsedMs: big.elapsedMs },
        });
        log(
          `${mode}: OK udpSockets=${after.udpSockets} relayBytesDelta=${relayDelta} ` +
            `largeFile=${sizeMB}MB/${big.elapsedMs}ms sha256=${big.sha256}`
        );
      } catch (err) {
        result.ok = false;
        result.error = String((err && err.stack) || err);
        if (pageLogs.length) result.pageLogs = pageLogs.slice(-30);
        throw err;
      } finally {
        try {
          await page.evaluate(() => window.__close());
        } catch {}
        await page.close();
        modeResults.push(result);
      }
    }

    console.log(JSON.stringify({ ok: true, modes: modeResults }, null, 2));
  } catch (err) {
    console.error('[e2e-browser] FAILED:', err && err.stack ? err.stack : err);
    for (const proc of processes) {
      const tail = tailFile(proc.logPath, 40);
      if (tail) console.error(`---- ${proc.name} log (${proc.logPath}) ----\n${tail}`);
    }
    console.error(JSON.stringify({ ok: false, modes: modeResults }, null, 2));
    process.exitCode = 1;
  } finally {
    if (browser) {
      try {
        await browser.close();
      } catch {}
    }
    if (staticSrv) staticSrv.close();
    if (upstream) upstream.server.close();
    for (const proc of processes.reverse()) {
      try {
        await proc.stop();
      } catch {}
    }
    if (!process.env.WE_E2E_KEEP) {
      try {
        fs.rmSync(workDir, { recursive: true, force: true });
      } catch {}
    } else {
      log(`保留测试目录：${workDir}`);
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
