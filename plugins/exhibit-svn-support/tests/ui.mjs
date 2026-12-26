// Real local HTML + Go JSON-RPC process, with an isolated project registry
// and simulated host receipts. No live account, install or todo store.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { createServer } from 'node:http';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';
import { createInterface } from 'node:readline';
import { fileURLToPath } from 'node:url';

const require = createRequire(process.env.HIMIND_FRONTEND_ROOT
  ? resolve(process.env.HIMIND_FRONTEND_ROOT, 'package.json') : import.meta.url);
const { chromium } = require('playwright');
const root = fileURLToPath(new URL('../', import.meta.url));
const server = createServer(async (request, response) => {
  let body = '';
  for await (const chunk of request) body += chunk;
  assert.equal(request.url, '/invoke');
  assert.deepEqual(JSON.parse(body), { capability: 'workspace.registry.project.list', input: {} });
  response.end(JSON.stringify({
    result: {
      revision: 'fixture',
      projects: [{ id: 'p1', name: '演示项目', status: 'active' }, { id: 'p2', name: '归档', status: 'archived' }],
      workspaces: [{ id: 'w1', project_id: 'p1', path: root }],
    },
  }));
});

server.listen(0, '127.0.0.1');
await once(server, 'listening');
const plugin = spawn('go', ['run', '.'], {
  cwd: root, windowsHide: true,
  env: {
    ...process.env,
    HIMIND_CAPABILITY_BROKER_URL: 'http://127.0.0.1:' + server.address().port + '/invoke',
    HIMIND_CAPABILITY_BROKER_TOKEN: 'ui-fixture',
  },
});
plugin.stderr.pipe(process.stderr);
const lines = createInterface({ input: plugin.stdout })[Symbol.asyncIterator]();
let sequence = 0;
async function invokePlugin(method, params) {
  assert.ok(method.startsWith('exhibit-svn-support.'));
  const id = ++sequence;
  plugin.stdin.write(JSON.stringify({ jsonrpc: '2.0', id, method, params }) + '\n');
  const line = await lines.next();
  assert.ok(!line.done);
  const reply = JSON.parse(line.value);
  assert.equal(reply.id, id);
  if (reply.error) throw new Error(reply.error.message);
  return reply.result;
}

const submitted = [];
const errors = [];
let browser;
try {
  browser = await chromium.launch(process.platform === 'win32' ? { channel: 'msedge' } : {});
  const page = await browser.newPage({ viewport: { width: 1120, height: 850 } });
  page.setDefaultTimeout(12000);
  page.on('pageerror', err => errors.push(err.message));
  await page.exposeFunction('testInvoke', async (command, { capabilityId, input }) => {
    assert.equal(command, 'invoke_plugin_view_capability');
    if (capabilityId !== 'host.todo.ingest.v1') return invokePlugin(capabilityId, input);
    submitted.push(input);
    switch (submitted.length) {
      case 1: return { todo_id: 'todo-1', status: 'inbox', revision: 1, replayed: false };
      case 2: return { todo_id: 'todo-1', status: 'needs_me', revision: 2, replayed: true };
      case 3: throw new Error('来源冲突');
      case 4: throw new Error('用户取消授权');
      default: throw new Error('unexpected resubmission');
    }
  });
  await page.addInitScript(() => { window.__TAURI_INTERNALS__ = { invoke: window.testInvoke }; });
  await page.goto(new URL('../ui/index.html', import.meta.url).href);

  const wait = (selector, text) => page.locator(selector).filter({ hasText: text }).first().waitFor();
  const input = name => page.locator('[name="' + name + '"]');
  const fit = async () => assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
  await input('project_id').selectOption('p1');
  assert.equal(await page.locator('#project option').count(), 2);
  assert.equal(await page.locator('#workspace option').count(), 2);
  await input('exhibit').fill('演示展项');
  await input('notification').selectOption('queued');
  await page.click('#inspect');
  await wait('#status', '修订号');
  await input('revision').fill('r297');
  await input('binding').selectOption('enabled');
  await input('target_group').fill('演示群');
  await input('feedback_id').fill('room:msg-1');
  await page.click('#inspect');
  await wait('#checks', '送达待核对');
  assert.equal(await page.locator('#checks li').count(), 3);
  assert.match(await page.innerText('#checks'), /演示群/);
  await fit();
  console.log('PASS project selection, invalid revision refusal and evidence at desktop width');

  await page.click('#prepare');
  await wait('#draft', '已排队');
  assert.equal(submitted.length, 0);
  await page.click('#ingest');
  await wait('#receipt', '已投递');
  assert.equal(submitted.length, 1);
  assert.deepEqual(Object.keys(submitted[0]).sort(), ['kind', 'message_ref', 'project_id', 'source_channel', 'source_ref', 'summary']);
  assert.equal(submitted[0].message_ref, 'room:msg-1');
  assert.equal(submitted[0].project_id, 'p1');
  assert.ok(await page.locator('#ingest').isHidden());
  console.log('PASS explicit confirmation and minimal host packet');

  await input('notification').selectOption('failed');
  assert.ok(await page.locator('#handoff').isHidden());
  await page.click('#prepare');
  await wait('#draft', '投递失败');
  await page.click('#ingest');
  await wait('#receipt', '已存在，保留原进度 · todo-1 · needs_me');
  assert.deepEqual(submitted[1], submitted[0]);
  console.log('PASS updated handoff preserves the original event and host progress');

  await input('exhibit').fill('另一展项');
  await page.click('#prepare');
  await page.click('#ingest');
  await wait('#receipt', '来源冲突');
  assert.equal(submitted[2].source_ref, submitted[0].source_ref);
  assert.notEqual(submitted[2].summary, submitted[0].summary);
  await page.click('#ingest');
  await wait('#receipt', '未获授权');
  assert.equal(submitted.length, 4);
  console.log('PASS explicit conflict and cancelled authorization, no automatic retry');

  await page.setViewportSize({ width: 360, height: 800 });
  await page.emulateMedia({ colorScheme: 'dark' });
  await input('text').fill('SVN 冲突怎么处理？');
  await page.click('#question button');
  await wait('#reply', '待审草稿');
  assert.ok(await page.locator('#reply details').count() >= 1);
  await input('project_facts').fill('仅作演示 <b>未发送</b>');
  await page.click('#question button');
  await wait('#reply', '<b>未发送</b>');
  assert.equal(await page.locator('#reply b').count(), 0);
  await fit();
  assert.deepEqual(errors, []);
  console.log('PASS cited draft, literal rendering, narrow dark layout, no page errors');
  console.log('5 passed, 0 failed, 0 skipped. Real Go plugin, simulated host and registry.');
} finally {
  await browser?.close();
  plugin.stdin.end();
  server.close();
}
