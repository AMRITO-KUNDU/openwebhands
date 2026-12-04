// Options page: paste the two values the CLI prints, save them, connect.
const relay = document.getElementById('relay');
const token = document.getElementById('token');
const status = document.getElementById('status');

function say(text, ok) {
  status.textContent = text;
  status.className = 'status ' + (ok ? 'ok' : 'bad');
}

chrome.storage.local.get(['relayUrl', 'token']).then((v) => {
  if (v.relayUrl) relay.value = v.relayUrl;
  if (v.token) token.value = v.token;
});

document.getElementById('save').addEventListener('click', async () => {
  const url = relay.value.trim();
  const tok = token.value.trim();
  if (!/^ws:\/\/127\.0\.0\.1:\d+\/extension$/.test(url)) {
    say('The relay URL must look like ws://127.0.0.1:8787/extension — loopback only.', false);
    return;
  }
  if (tok.length < 32) {
    say('That token looks too short. Copy the whole value the CLI printed.', false);
    return;
  }
  await chrome.storage.local.set({ relayUrl: url, token: tok });
  // The worker reconnects on its keepalive alarm, so this takes effect within
  // half a minute without the page having to reach into the worker.
  say('Saved. Connecting within 30 seconds — watch the toolbar badge.', true);
});
