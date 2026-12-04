// openwebhands extension worker.
//
// It is a transport. The agent's tool calls arrive over a loopback WebSocket, are
// turned into CDP commands, and are run in this browser with chrome.debugger —
// the browser you are already signed into, with your tabs, your cookies and your
// extensions. Nothing leaves the machine except what the agent itself sends to
// its model.
//
// Three rules shape this file:
//   1. Only tabs this extension opened, or that you lent it, are ever touched.
//   2. A tab handed to you is not acted on until you press Continue.
//   3. A page cannot fake the handoff: only a real click resumes it.

const PROTOCOL_VERSION = 1;
const ALARM = 'owh-keepalive';
const RECONNECT_MS = 1500;

/** tabId -> {attached: boolean, lent: boolean, group?: number} */
const tabs = new Map();
/** tabId -> resolve() waiting on the person */
const handoffs = new Map();

let socket = null;
let connecting = false;
let readOnly = false;

// ---------------------------------------------------------------- connection

async function config() {
  const { relayUrl, token } = await chrome.storage.local.get(['relayUrl', 'token']);
  return { relayUrl, token };
}

async function connect() {
  if (connecting || (socket && socket.readyState === WebSocket.OPEN)) return;
  connecting = true;
  try {
    const { relayUrl, token } = await config();
    if (!relayUrl || !token) {
      await badge('?', '#8a6a12', 'openwebhands: open the extension options and paste the relay URL and token');
      return;
    }
    socket = new WebSocket(relayUrl);

    socket.onopen = () => {
      socket.send(JSON.stringify({
        type: 'hello',
        token,
        version: PROTOCOL_VERSION,
        browser: navigator.userAgent,
      }));
    };

    socket.onmessage = (event) => {
      let msg;
      try { msg = JSON.parse(event.data); } catch { return; }
      if (msg.type === 'welcome') {
        badge('on', '#2f5d3a', 'openwebhands is connected');
        return;
      }
      if (msg.type === 'denied') {
        badge('!', '#a4241b', 'openwebhands refused the connection: ' + (msg.reason || 'bad token'));
        socket.close();
        return;
      }
      if (msg.type === 'call') handleCall(msg);
    };

    socket.onclose = () => {
      socket = null;
      badge('', '#5b6675', 'openwebhands is not connected');
      setTimeout(connect, RECONNECT_MS);
    };
    socket.onerror = () => { /* onclose follows */ };
  } finally {
    connecting = false;
  }
}

async function badge(text, color, title) {
  try {
    await chrome.action.setBadgeText({ text });
    await chrome.action.setBadgeBackgroundColor({ color });
    await chrome.action.setTitle({ title });
  } catch { /* the action may be gone during shutdown */ }
}

function send(obj) {
  if (socket && socket.readyState === WebSocket.OPEN) socket.send(JSON.stringify(obj));
}

function event(name, payload) {
  send({ type: 'event', event: name, ...payload });
}

chrome.alarms.create(ALARM, { periodInMinutes: 0.5 });
chrome.alarms.onAlarm.addListener((a) => { if (a.name === ALARM) connect(); });
chrome.runtime.onStartup.addListener(connect);
chrome.runtime.onInstalled.addListener(connect);
connect();

// ------------------------------------------------------------------- calls

async function handleCall(msg) {
  try {
    const result = await dispatch(msg);
    send({ type: 'result', id: msg.id, ok: true, result: result === undefined ? null : result });
  } catch (err) {
    send({ type: 'result', id: msg.id, ok: false, error: String(err && err.message ? err.message : err) });
  }
}

async function dispatch(msg) {
  switch (msg.op) {
    case 'ping': return { ok: true, version: PROTOCOL_VERSION };
    case 'cdp': return cdp(msg.tab, msg.method, msg.params || {});
    case 'newTab': return newTab(msg.args || {});
    case 'tabs': return listTabs();
    case 'activate': return activate(msg.args.tab);
    case 'closeTab': return closeTab(msg.args.tab);
    case 'resolve': return resolve(msg.tab, msg.args.identifier);
    case 'deepScan': return deepScan(msg.tab);
    case 'block': return findBlock(msg.tab);
    case 'handoff': return handoff(msg.tab, msg.args || {});
    case 'readOnly': readOnly = !!msg.args.readOnly; return { readOnly };
    case 'webmcp': return webmcpTools(msg.tab);
    case 'webmcpCall': return webmcpCall(msg.tab, msg.args);
    case 'blockURLs': return blockURLs(msg.tab, msg.args.patterns || []);
    default: throw new Error(`unknown op ${msg.op}`);
  }
}

// --------------------------------------------------------------- tab plumbing

async function ensureAttached(tabId) {
  const state = tabs.get(tabId);
  if (state && state.attached) return;
  await chrome.debugger.attach({ tabId }, '1.3');
  tabs.set(tabId, { ...(state || {}), attached: true });
}

async function cdp(tabId, method, params) {
  if (!tabs.has(tabId)) throw new Error(`tab ${tabId} is not one of the agent's tabs`);
  await ensureAttached(tabId);
  return chrome.debugger.sendCommand({ tabId }, method, params || {});
}

async function newTab({ url, active }) {
  const tab = await chrome.tabs.create({ url: url || 'about:blank', active: !!active });
  tabs.set(tab.id, { attached: false, lent: false });
  try {
    const groupId = await chrome.tabs.group({ tabIds: [tab.id] });
    await chrome.tabGroups.update(groupId, { title: 'agent', color: 'orange', collapsed: true });
    tabs.get(tab.id).group = groupId;
  } catch { /* grouping is a courtesy, not a requirement */ }
  await ensureAttached(tab.id);
  return { id: tab.id, url: tab.url || url || '', title: tab.title || '' };
}

async function listTabs() {
  const out = [];
  for (const id of tabs.keys()) {
    try {
      const tab = await chrome.tabs.get(id);
      out.push({ id, url: tab.url || '', title: tab.title || '' });
    } catch { tabs.delete(id); }
  }
  return out;
}

async function activate(tabId) {
  await chrome.tabs.update(tabId, { active: true });
  return { ok: true };
}

async function closeTab(tabId) {
  try { await chrome.debugger.detach({ tabId }); } catch { /* already gone */ }
  tabs.delete(tabId);
  try { await chrome.tabs.remove(tabId); } catch { /* already closed */ }
  return { ok: true };
}

// ------------------------------------------------------------ element resolve

/**
 * resolve finds one element by the name the outline showed. It refuses ambiguity:
 * two controls with the same name is a page telling us it does not know which one
 * we meant, and guessing there is how an agent deletes the wrong row.
 */
async function resolve(tabId, identifier) {
  const id = String(identifier || '');
  if (!id) throw new Error('empty identifier');

  // A node id the caller already has is exact; use it.
  const nodeMatch = id.match(/^node:(\d+)$/);
  if (nodeMatch) {
    const backendNodeId = Number(nodeMatch[1]);
    const { object } = await cdp(tabId, 'DOM.resolveNode', { backendNodeId });
    return withBox(tabId, object.objectId, '');
  }

  // Otherwise the identifier is an accessible name, possibly ax:role:name:nth.
  let name = id;
  const ax = id.match(/^ax:([^:]+):(.*?)(?::(\d+))?$/);
  if (ax) name = ax[2];

  const { searchId, resultCount } = await cdp(tabId, 'DOM.performSearch', { query: name });
  if (!resultCount) throw new Error(`no element matches ${JSON.stringify(name)}`);
  const { nodeIds } = await cdp(tabId, 'DOM.getSearchResults', {
    searchId, fromIndex: 0, toIndex: Math.min(resultCount, 20),
  });
  await cdp(tabId, 'DOM.discardSearchResults', { searchId }).catch(() => {});

  const wanted = ax && ax[3] !== undefined ? Number(ax[3]) : null;
  const usable = [];
  for (const nodeId of nodeIds) {
    try {
      const { object } = await cdp(tabId, 'DOM.resolveNode', { nodeId });
      const box = await cdp(tabId, 'DOM.getBoxModel', { objectId: object.objectId }).catch(() => null);
      if (!box) continue;                       // no box: not something a person could click
      const q = box.model.content;
      usable.push({
        objectId: object.objectId,
        x: Math.min(q[0], q[2], q[4], q[6]),
        y: Math.min(q[1], q[3], q[5], q[7]),
        w: Math.max(q[0], q[2], q[4], q[6]) - Math.min(q[0], q[2], q[4], q[6]),
        h: Math.max(q[1], q[3], q[5], q[7]) - Math.min(q[1], q[3], q[5], q[7]),
        name,
      });
    } catch { /* a node that vanished mid-scan */ }
  }

  if (!usable.length) throw new Error(`no visible element matches ${JSON.stringify(name)}`);
  if (wanted !== null) {
    if (!usable[wanted]) throw new Error(`${JSON.stringify(name)} has no element ${wanted}`);
    return usable[wanted];
  }
  if (usable.length > 1) {
    throw new Error(`${JSON.stringify(name)} matches ${usable.length} elements: say which one, or use a handle`);
  }
  return usable[0];
}

async function withBox(tabId, objectId, name) {
  const box = await cdp(tabId, 'DOM.getBoxModel', { objectId });
  const q = box.model.content;
  return {
    objectId,
    x: Math.min(q[0], q[2], q[4], q[6]),
    y: Math.min(q[1], q[3], q[5], q[7]),
    w: Math.max(q[0], q[2], q[4], q[6]) - Math.min(q[0], q[2], q[4], q[6]),
    h: Math.max(q[1], q[3], q[5], q[7]) - Math.min(q[1], q[3], q[5], q[7]),
    name,
  };
}

// ------------------------------------------------------------------- deep scan

const DEEP_SCAN = `(() => {
  const out = [];
  const roleOf = (el) => el.getAttribute('role') || (
    el.tagName === 'A' ? 'link' : el.tagName === 'BUTTON' ? 'button' :
    el.tagName === 'INPUT' ? (el.type === 'checkbox' ? 'checkbox' : el.type === 'radio' ? 'radio' : 'textbox') :
    el.tagName === 'SELECT' ? 'combobox' : el.tagName === 'TEXTAREA' ? 'textbox' : '');
  const nameOf = (el) => (el.getAttribute('aria-label') || el.innerText || el.value ||
    el.getAttribute('placeholder') || el.getAttribute('name') || '').trim().slice(0, 120);
  const selector = (el) => {
    if (el.id) return '#' + CSS.escape(el.id);
    const bits = [];
    let cur = el;
    while (cur && cur.nodeType === 1 && bits.length < 6) {
      let part = cur.tagName.toLowerCase();
      if (cur.parentElement) {
        const sibs = [...cur.parentElement.children].filter(s => s.tagName === cur.tagName);
        if (sibs.length > 1) part += ':nth-of-type(' + (sibs.indexOf(cur) + 1) + ')';
      }
      bits.unshift(part);
      cur = cur.parentElement;
    }
    return bits.join(' > ');
  };
  const walk = (root, depth) => {
    if (depth > 8) return;
    for (const el of root.querySelectorAll('*')) {
      const role = roleOf(el);
      const name = nameOf(el);
      if (role && name) out.push({ role, name, path: { selector: selector(el) }, context: '' });
      if (el.shadowRoot) walk(el.shadowRoot, depth + 1);
    }
  };
  walk(document, 0);
  return out.slice(0, 400);
})()`;

async function deepScan(tabId) {
  const res = await cdp(tabId, 'Runtime.evaluate', {
    expression: DEEP_SCAN, returnByValue: true, awaitPromise: true,
  });
  return res.result?.value ?? [];
}

// ---------------------------------------------------------------- login block

/**
 * findBlock reports what is stopping the flow and waiting on a person. It is
 * deliberately narrow: a one-time-code field, or a QR drawn on screen. Anything
 * wider would start guessing at what a person needs to do.
 */
async function findBlock(tabId) {
  const res = await cdp(tabId, 'Runtime.evaluate', {
    returnByValue: true,
    expression: `(() => {
      const otp = document.querySelector('input[autocomplete="one-time-code"], input[name*="otp" i], input[id*="otp" i]');
      if (otp) {
        const label = otp.getAttribute('aria-label') || otp.getAttribute('placeholder') ||
          (otp.labels && otp.labels[0] && otp.labels[0].innerText) || 'one-time code';
        return { kind: 'code', detail: 'the page is waiting for a one-time code', where: String(label).trim() };
      }
      const img = [...document.images].find(i => i.width >= 120 && i.height >= 120 && /qr|code/i.test(i.alt || i.src || ''));
      if (img) {
        const r = img.getBoundingClientRect();
        return { kind: 'qr', detail: 'the page is showing a code to scan', box: [r.left, r.top, r.width, r.height] };
      }
      return { kind: '' };
    })()`,
  });
  return res.result?.value ?? { kind: '' };
}

// -------------------------------------------------------------------- handoff

/**
 * handoff gives a tab to the person for a login, a 2FA prompt or a payment, and
 * waits for a real click on the card. The page cannot fake it: the card lives in
 * a closed shadow root with its own listener, and the click must come from a
 * trusted event on that button.
 */
async function handoff(tabId, { reason, timeoutMs }) {
  const ms = Math.max(5000, Math.min(timeoutMs || 900000, 900000));
  await chrome.scripting.executeScript({ target: { tabId }, files: ['src/handoff.js'] });
  await chrome.scripting.insertCSS({ target: { tabId }, files: ['src/handoff.css'] });

  const done = new Promise((resolvePromise) => {
    handoffs.set(tabId, resolvePromise);
  });
  event('handoff', { tab: tabId, state: 'waiting' });
  await badge('…', '#a4241b', 'openwebhands is waiting for you');

  const timer = setTimeout(() => {
    if (handoffs.has(tabId)) {
      handoffs.delete(tabId);
      event('handoff', { tab: tabId, state: 'timeout' });
    }
  }, ms);

  try {
    const outcome = await done;
    return { resumed: outcome === 'continue' };
  } finally {
    clearTimeout(timer);
    handoffs.delete(tabId);
    event('handoff', { tab: tabId, state: 'done' });
    await badge('on', '#2f5d3a', 'openwebhands is connected');
  }
}

// The card talks back through a runtime message rather than a shared global, so
// nothing on the page can reach the channel.
chrome.runtime.onMessage.addListener((msg, sender) => {
  if (!msg || msg.owh !== 'handoff') return;
  const tabId = sender.tab && sender.tab.id;
  const pending = handoffs.get(tabId);
  if (pending) pending(msg.action === 'continue' ? 'continue' : 'cancel');
});

// ---------------------------------------------------------- webmcp / blocking

async function webmcpTools(tabId) {
  const res = await cdp(tabId, 'Runtime.evaluate', {
    returnByValue: true, awaitPromise: true,
    expression: `(async () => {
      const ctx = navigator.modelContext;
      if (!ctx || !ctx.getTools) return [];
      const tools = await ctx.getTools();
      return (tools || []).map(t => ({
        name: t.name, description: t.description || '',
        inputSchema: JSON.stringify(t.inputSchema || {}),
      }));
    })()`,
  }).catch(() => null);
  return res?.result?.value ?? [];
}

async function webmcpCall(tabId, args) {
  const payload = JSON.stringify(args || {});
  const res = await cdp(tabId, 'Runtime.evaluate', {
    returnByValue: true, awaitPromise: true,
    expression: `(async () => {
      const { name, args } = ${payload};
      const ctx = navigator.modelContext;
      if (!ctx || !ctx.callTool) throw new Error('this page exposes no tools');
      const out = await ctx.callTool(name, args || {});
      return JSON.stringify(out);
    })()`,
  });
  return res.result?.value ?? 'null';
}

/** blockURLs installs request blocking for this tab only. */
async function blockURLs(tabId, patterns) {
  await cdp(tabId, 'Network.enable', {});
  const list = patterns.map(p => `*${p}*`);
  await cdp(tabId, 'Network.setBlockedURLs', { urls: list });
  return { blocked: list.length };
}

// ------------------------------------------------------------------ lifecycle

chrome.tabs.onRemoved.addListener((tabId) => {
  tabs.delete(tabId);
  handoffs.delete(tabId);
  event('closed', { tab: tabId });
});

chrome.debugger.onDetach.addListener((source) => {
  const state = tabs.get(source.tabId);
  if (state) state.attached = false;
});

/**
 * Lend this tab to the agent. This is the feature people mean by "use my
 * browser": the tab you are already on, with the login you already have.
 */
chrome.action.onClicked.addListener(async (tab) => {
  if (!tab || !tab.id) return;
  const state = tabs.get(tab.id);
  if (state && state.lent) {
    tabs.delete(tab.id);
    try { await chrome.debugger.detach({ tabId: tab.id }); } catch { /* already gone */ }
    await badge('', '#5b6675', 'tab taken back');
    return;
  }
  tabs.set(tab.id, { attached: false, lent: true });
  try {
    const groupId = await chrome.tabs.group({ tabIds: [tab.id] });
    await chrome.tabGroups.update(groupId, { title: 'agent', color: 'orange', collapsed: true });
  } catch { /* grouping is a courtesy */ }
  await badge('on', '#2f5d3a', 'this tab is lent to openwebhands — click again to take it back');
});
