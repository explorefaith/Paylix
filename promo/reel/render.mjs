#!/usr/bin/env node
// Headless frame renderer: drives Chromium via CDP, seeks the reel timeline,
// captures 1080x1920 PNG frames. Usage: node render.mjs <t0> <t1> <fps> <outdir> [quality]
import { spawn } from 'node:child_process';
import { mkdir, writeFile, rm } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import path from 'node:path';
import http from 'node:http';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const [t0s, t1s, fpss, outdir, qs] = process.argv.slice(2);
const t0 = parseFloat(t0s), t1 = parseFloat(t1s), fps = parseFloat(fpss || '30');
const out = path.resolve(outdir || path.join(here, 'frames'));
const quality = parseInt(qs || '90', 10);
const CHROME = process.env.CHROME || `${process.env.HOME}/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell`;
const PORT = 9317;

const sleep = ms => new Promise(r => setTimeout(r, ms));

function getJSON(p) {
  return new Promise((res, rej) => {
    http.get(`http://127.0.0.1:${PORT}${p}`, r => {
      let d = ''; r.on('data', c => d += c); r.on('end', () => res(JSON.parse(d)));
    }).on('error', rej);
  });
}

await mkdir(out, { recursive: true });
const profile = path.join(out, '.cdp-profile');
const proc = spawn(CHROME, [
  '--headless', '--no-sandbox', '--disable-gpu', '--hide-scrollbars',
  `--remote-debugging-port=${PORT}`, `--user-data-dir=${profile}`,
  '--window-size=1080,1920', '--force-device-scale-factor=1',
  '--autoplay-policy=no-user-gesture-required', 'about:blank',
], { stdio: ['ignore', 'ignore', 'pipe'] });
let stderr = '';
proc.stderr.on('data', d => { stderr += d; });

let ws;
try {
  let target;
  for (let i = 0; i < 60 && !target; i++) {
    try { target = (await getJSON('/json/list')).find(t => t.type === 'page'); } catch {}
    if (!target) await sleep(250);
  }
  if (!target) throw new Error('CDP target never appeared: ' + stderr.slice(-500));

  ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
  let id = 0; const pending = new Map();
  const send = (method, params = {}) => new Promise(res => {
    const mid = ++id; pending.set(mid, res);
    ws.send(JSON.stringify({ id: mid, method, params }));
  });
  ws.onmessage = ev => {
    const m = JSON.parse(ev.data);
    if (m.id && pending.has(m.id)) { pending.get(m.id)(m.result || m.error); pending.delete(m.id); }
  };

  await send('Page.enable');
  await send('Runtime.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1080, height: 1920, deviceScaleFactor: 1, mobile: false });
  await send('Page.navigate', { url: 'file://' + path.join(here, 'reel.html') });
  // wait for timeline API
  for (let i = 0; i < 80; i++) {
    const r = await send('Runtime.evaluate', { expression: 'typeof window.__setTime', returnByValue: true });
    if (r?.result?.value === 'function') break;
    await sleep(200);
  }
  await send('Runtime.evaluate', { expression: 'window.__setTime(0)' });

  const total = Math.round((t1 - t0) * fps);
  const t00 = Date.now();
  for (let i = 0; i <= total; i++) {
    const t = t0 + i / fps;
    const r = await send('Runtime.evaluate', { expression: `window.__setTime(${t.toFixed(4)})` });
    if (r?.error || r?.exceptionDetails) {
      console.error('EVAL FAIL at', t, JSON.stringify(r).slice(0, 400)); break;
    }
    const shot = await send('Page.captureScreenshot', { format: 'jpeg', quality, fromSurface: true });
    if (!shot?.data) { console.error('SHOT FAIL at', t, JSON.stringify(shot).slice(0, 300)); break; }
    const name = `f_${i.toString().padStart(5, '0')}.jpg`;
    await writeFile(path.join(out, name), Buffer.from(shot.data, 'base64'));
    if (i % 60 === 0) console.log(`frame ${i}/${total} t=${t.toFixed(2)}s (${((Date.now() - t00) / 1000).toFixed(1)}s elapsed)`);
  }
  console.log(`DONE ${total + 1} frames -> ${out}`);
} finally {
  try { ws && ws.close(); } catch {}
  proc.kill('SIGKILL');
  await sleep(400);
  if (existsSync(profile)) await rm(profile, { recursive: true, force: true }).catch(() => {});
}
