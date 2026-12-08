// The Go test supplies the exact resources/read content on stdin.
const { readFileSync } = require('node:fs');
const { createRequire } = require('node:module');
const { resolve } = require('node:path');
const assert = require('node:assert/strict');
const webRequire = createRequire(resolve('../../web/package.json'));
const { chromium } = webRequire(process.env.PLAYWRIGHT_DIR || 'playwright');

async function run() {
  const resource = JSON.parse(readFileSync(0, 'utf8'));
  const view = resource.uri.split('/').pop();
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM });
  try {
    const page = await browser.newPage();
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    const assets = resource._meta.ui.csp.resourceDomains.join(' ');
    await page.route('**/*', route => {
      switch (route.request().url()) {
        case 'https://host.example/':
          return route.fulfill({contentType: 'text/html', body: '<!doctype html><body></body>'});
        case 'https://sandbox.example/':
          return route.fulfill({contentType: 'text/html', body: resource.text,
            headers: {'Content-Security-Policy': `default-src 'none'; script-src 'unsafe-inline' ${assets}; style-src 'unsafe-inline'`}});
        case 'https://screens.example/assets/photo-process.js':
          return route.fulfill({contentType: 'text/javascript', path: '../web/static/assets/photo-process.js'});
        default:
          return route.abort();
      }
    });
    await page.goto('https://host.example/');
    await page.evaluate(view => {
      const frame = document.createElement('iframe');
      frame.sandbox = 'allow-scripts';
      const site = 'salon';
      const results = {'passcode': {site}, 'photo-picker': {namespace: 'photos'},
        'my-sites': {sites: [{name: site}]}, 'dashboard': {days: []}};
      window.addEventListener('message', ({source, data}) => {
        if (source !== frame.contentWindow || data.jsonrpc !== '2.0') return;
        const send = msg => source.postMessage({jsonrpc: '2.0', ...msg}, '*');
        if (data.method === 'ui/initialize' && data.params.protocolVersion === '2026-01-26') {
          send({id: data.id, result: {protocolVersion: data.params.protocolVersion,
            hostInfo: {name: 'Test host', version: '1'}, hostCapabilities: {serverTools: {}}, hostContext: {}}});
        } else if (data.method === 'ui/notifications/initialized') {
          send({method: 'ui/notifications/tool-input', params: {arguments: {site}}});
          send({method: 'ui/notifications/tool-result', params: {content: [], structuredContent: results[view]}});
        } else if (data.method === 'tools/call') {
          const state = data.params.name === 'passcode_screen_open' ? {site, passcode_protected: false} : {};
          send({id: data.id, result: {content: [], structuredContent: state}});
        }
      });
      frame.src = 'https://sandbox.example/';
      document.body.append(frame);
    }, view);
    const frame = page.frameLocator('iframe');
    const ready = {passcode: '#set:enabled', 'photo-picker': '#add:enabled', 'my-sites': '#rows button', dashboard: '#chart [title]'}[view];
    await frame.locator(ready).first().waitFor({timeout: 5000});
    assert.equal(await frame.locator('body').evaluate(() => typeof window.openai), 'undefined');
    assert.deepEqual(errors, []);
    console.log(view + ' initialized and rendered the tool result');
  } finally {
    await browser.close();
  }
}
run().catch(error => { console.error(error); process.exitCode = 1; });
