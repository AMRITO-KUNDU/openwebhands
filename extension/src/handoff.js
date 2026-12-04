// The handoff card.
//
// Injected only into a tab the agent owns, into a closed shadow root, and it is
// the only thing that can resume a paused agent. A page cannot press it, style
// it, or read it: a trusted click on the real button is the whole handshake.

(() => {
  const HOST_ID = '__owh_handoff_host';

  function remove() {
    const old = document.getElementById(HOST_ID);
    if (old) old.remove();
  }

  if (document.getElementById(HOST_ID)) {
    // Already showing: leave it alone rather than stacking a second card.
    return;
  }

  const host = document.createElement('div');
  host.id = HOST_ID;
  host.style.cssText = 'all:initial;position:fixed;inset:0;z-index:2147483647;pointer-events:none';
  const root = host.attachShadow({ mode: 'closed' });

  const wrap = document.createElement('div');
  wrap.className = 'card';
  wrap.setAttribute('role', 'dialog');
  wrap.setAttribute('aria-modal', 'true');
  wrap.setAttribute('aria-label', 'openwebhands needs you');

  const title = document.createElement('p');
  title.className = 'title';
  title.textContent = 'Your turn';

  const body = document.createElement('p');
  body.className = 'body';
  body.textContent = 'Finish the step the agent cannot do for you — sign in, enter a code, or approve the payment. Then press Continue.';

  const row = document.createElement('div');
  row.className = 'row';

  const go = document.createElement('button');
  go.className = 'go';
  go.textContent = 'Continue';
  go.addEventListener('click', () => {
    chrome.runtime.sendMessage({ owh: 'handoff', action: 'continue' });
    remove();
  });

  const stop = document.createElement('button');
  stop.className = 'stop';
  stop.textContent = 'Stop the agent';
  stop.addEventListener('click', () => {
    chrome.runtime.sendMessage({ owh: 'handoff', action: 'cancel' });
    remove();
  });

  row.append(go, stop);
  wrap.append(title, body, row);
  root.append(wrap);
  document.documentElement.append(host);

  // Escape cancels rather than hiding: a card that vanishes without telling the
  // agent leaves it waiting until the lease runs out.
  const onKey = (e) => {
    if (e.key === 'Escape') {
      chrome.runtime.sendMessage({ owh: 'handoff', action: 'cancel' });
      remove();
      window.removeEventListener('keydown', onKey, true);
    }
  };
  window.addEventListener('keydown', onKey, true);

  go.focus({ preventScroll: true });
})();
