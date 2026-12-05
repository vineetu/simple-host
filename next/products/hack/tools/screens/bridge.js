/* Standard MCP Apps transport. No credentials or direct API requests. */
(function () {
  'use strict';
  let nextID = 0, context = {}, initialized = false, parentOrigin = '*';
  const pending = new Map(), handlers = new Map();
  const send = message => window.parent.postMessage({ jsonrpc: '2.0', ...message }, parentOrigin);
  const notify = (method, params) => send({ method, params });
  function request(method, params) {
    const id = ++nextID;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => { pending.delete(id); reject(new Error('The chat app did not respond. Try again.')); }, 60000);
      pending.set(id, { resolve, reject, timer, method });
      send({ id, method, params });
    });
  }
  function hostContext(update) {
    const previousMode = context.displayMode;
    context = { ...context, ...update };
    const theme = context.theme || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
    document.documentElement.dataset.theme = theme === 'dark' ? 'dark' : 'light';
    const host = context.hostInfo?.name || '';
    document.documentElement.dataset.host = /claude/i.test(host) ? 'claude' : 'default';
    for (const [key, value] of Object.entries(context.styles?.variables || {})) {
      if (key.startsWith('--') && typeof value === 'string') document.documentElement.style.setProperty(key, value);
    }
    if (currentCard && context.displayMode !== previousMode) currentCard();
  }
  window.addEventListener('message', event => {
    if (event.source !== window.parent || !event.data || event.data.jsonrpc !== '2.0') return;
    const message = event.data;
    if (!message.method && pending.has(message.id)) {
      const wait = pending.get(message.id); pending.delete(message.id); clearTimeout(wait.timer);
      if (message.error) wait.reject(new Error(message.error.message || 'The chat app could not finish this action.'));
      else {
        // Opaque sandbox proxy origins cannot be used as targetOrigin.
        if (wait.method === 'ui/initialize') parentOrigin = event.origin && event.origin !== 'null' ? event.origin : '*';
        wait.resolve(message.result);
      }
      return;
    }
    if (message.method === 'ui/notifications/host-context-changed') hostContext(message.params || {});
    if (message.method === 'ui/resource-teardown') {
      const teardown = handlers.get('teardown');
      if (teardown) teardown();
      for (const wait of pending.values()) { clearTimeout(wait.timer); wait.reject(new Error('Closed')); }
      pending.clear(); send({ id: message.id, result: {} }); return;
    }
    const handler = handlers.get(message.method);
    if (handler) handler(message.params || {});
    else if (message.id !== undefined) send({ id: message.id, error: { code: -32601, message: 'Method not supported' } });
  });
  let currentCard;
  function displayCard(main, title, summary, render) {
    function paint() {
      if (context.displayMode === 'fullscreen') {
        const workspace = document.createElement('div');
        main.replaceChildren(workspace);
        render(workspace);
        return;
      }
      const heading = document.createElement('h2'), text = document.createElement('p');
      heading.textContent = title; text.textContent = summary;
      main.replaceChildren(heading, text);
      if (context.availableDisplayModes && !context.availableDisplayModes.includes('fullscreen')) return;
      const button = document.createElement('button');
      button.type = 'button'; button.className = 'btn'; button.textContent = 'Open fullscreen';
      main.append(button);
      button.onclick = async () => {
        button.disabled = true;
        try {
          const result = await window.SHApp.requestDisplayMode('fullscreen');
          if (result.mode === 'fullscreen' && currentCard === paint && context.displayMode !== 'fullscreen') {
            hostContext({ displayMode: result.mode });
          } else if (button.isConnected) { button.textContent = 'Fullscreen unavailable'; }
        } catch { button.textContent = 'Fullscreen unavailable'; }
      };
    }
    currentCard = paint; paint();
  }
  window.SHApp = {
    displayCard,
    resetCard(main) {
      currentCard = undefined;
      const notice = document.createElement('div');
      main.replaceChildren(notice);
      return notice;
    },
    // Raw results retain host-only metadata (for example chart series).
    callToolResult: async (name, args = {}) => {
      const result = await request('tools/call', { name, arguments: args });
      if (result.isError) throw new Error(result.content?.find(item => item.type === 'text')?.text || 'Could not load this data. Try again.');
      return result;
    },

    get hostContext() { return context; },
    onTeardown: handler => handlers.set('teardown', handler),
    updateModelContext: text => request('ui/update-model-context', { content: [{ type: 'text', text }] }),
    on: (method, handler) => handlers.set('ui/notifications/' + method, handler),
    callTool: async (name, args = {}) => {
      const result = await request('tools/call', { name, arguments: args });
      if (result.isError) throw new Error(result.content?.find(item => item.type === 'text')?.text || 'Could not save. Try again.');
      if (result.structuredContent) return result.structuredContent;
      const text = result.content?.find(item => item.type === 'text')?.text;
      return text ? JSON.parse(text) : {};
    },
    // Callers must use a URL returned by a server tool, never visitor input.
    openLink: url => {
      if (new URL(url).protocol !== 'https:') return Promise.reject(new Error('Only HTTPS links can be opened.'));
      return request('ui/open-link', { url });
    },
    requestDisplayMode: mode => request('ui/request-display-mode', { mode }),
    start: async () => {
      hostContext({});
      const result = await request('ui/initialize', {
        protocolVersion: '2026-01-26', appInfo: { name: 'Simple Hack', version: '1.0.0' },
        appCapabilities: { availableDisplayModes: ['inline', 'fullscreen'] }
      });
      window.SHApp.hostCapabilities = result.hostCapabilities || {};
      hostContext({ ...result.hostContext, hostInfo: result.hostInfo });
      initialized = true;
      notify('ui/notifications/initialized', {});
      const resize = () => {
        if (initialized) notify('ui/notifications/size-changed', { height: Math.ceil(document.body.getBoundingClientRect().height), width: document.documentElement.clientWidth });
      };
      new ResizeObserver(resize).observe(document.body);
      resize();
    }
  };
})();
