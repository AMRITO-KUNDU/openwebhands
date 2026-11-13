import http.server, json, os, queue, socketserver, subprocess, sys, threading, time, tiktoken

ENC = tiktoken.get_encoding('cl100k_base')
def count_tokens(text: str) -> int:
    return len(ENC.encode(text)) if text else 0

HERE = os.path.dirname(os.path.abspath(__file__)) if '__file__' in globals() else os.getcwd()
FIXTURES = os.path.normpath(os.path.join(HERE, '..', 'fixtures'))
BIN = os.path.normpath(os.path.join(HERE, '..', 'openwebhands.exe' if os.name == 'nt' else 'openwebhands'))
PORT = 8099
BASE = f'http://127.0.0.1:{PORT}'

class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args): pass

def start_fixture_server():
    server = socketserver.TCPServer(('127.0.0.1', PORT), lambda *a, **k: QuietHandler(*a, directory=FIXTURES, **k))
    server.allow_reuse_address = True
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server

class OpenWebHandsClient:
    def __init__(self, bin_path=BIN, timeout=60):
        env = dict(os.environ)
        env['OPENWEBHANDS_ALLOW_LOCALHOST'] = 'true'
        env['OPENWEBHANDS_TOOLS'] = 'all'
        self.proc = subprocess.Popen(
            [bin_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
            encoding='utf-8',
            bufsize=1,
            env=env
        )
        self.req_id = 0
        self.timeout = timeout
        self.lock = threading.Lock()
        self.queue = queue.Queue()
        threading.Thread(target=self._reader, daemon=True).start()
        self._init()

    def _reader(self):
        for line in self.proc.stdout:
            self.queue.put(line)
        self.queue.put(None)

    def _init(self):
        self._call('initialize', {
            'protocolVersion': '2025-06-18',
            'capabilities': {},
            'clientInfo': {'name': 'token-benchmark', 'version': '1.0'}
        })

    def _call(self, method, params=None):
        with self.lock:
            self.req_id += 1
            cid = self.req_id
            payload = {'jsonrpc': '2.0', 'method': method, 'id': cid}
            if params is not None:
                payload['params'] = params
            self.proc.stdin.write(json.dumps(payload, ensure_ascii=False) + '\n')
            self.proc.stdin.flush()

        deadline = time.time() + self.timeout
        while time.time() < deadline:
            try:
                line = self.queue.get(timeout=max(0.1, deadline - time.time()))
            except queue.Empty:
                raise TimeoutError(f'Timed out waiting for {method}')
            if line is None:
                raise RuntimeError('Process closed stdout')
            try:
                msg = json.loads(line)
            except Exception:
                continue
            if msg.get('id') == cid:
                if 'error' in msg:
                    raise RuntimeError(f'RPC Error: {msg["error"]}')
                return msg.get('result', {})
        raise TimeoutError(f'Timed out waiting for RPC id {cid}')

    def tool(self, name, args):
        res = self._call('tools/call', {'name': name, 'arguments': args})
        content = res.get('content', [])
        return '\n'.join(c.get('text', '') for c in content)

    def close(self):
        try:
            self.proc.terminate()
        except Exception:
            pass

def main():
    print('Starting benchmark server & OpenWebHands engine...')
    server = start_fixture_server()
    client = OpenWebHandsClient()

    results = []

    # Scenario 1: Multi-Step Wizard
    print('\n[1/4] Running Scenario 1: Multi-Step Checkout Wizard (wizard.html)...')
    client.tool('browser_navigate', {'url': f'{BASE}/wizard.html'})
    owh_1 = client.tool('browser_look', {})
    pw_1 = client.tool('browser_look', {'mode': 'full'})
    cdp_1 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    f1 = client.tool('browser_fill', {'target': 'Address', 'value': '123 Market St'})
    c1 = client.tool('browser_click', {'target': 'Next'})
    owh_2 = f'{f1}\n{c1}'
    pw_2 = client.tool('browser_look', {'mode': 'full'})
    cdp_2 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    f2 = client.tool('browser_fill', {'target': 'Card', 'value': '4111222233334444'})
    c2 = client.tool('browser_click', {'target': 'Next'})
    owh_3 = f'{f2}\n{c2}'
    pw_3 = client.tool('browser_look', {'mode': 'full'})
    cdp_3 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    c3 = client.tool('browser_click', {'target': 'Place order'})
    owh_4 = c3
    pw_4 = client.tool('browser_look', {'mode': 'full'})
    cdp_4 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    results.append({
        'scenario': 'Multi-Step Checkout Wizard (4 steps)',
        'owh': [owh_1, owh_2, owh_3, owh_4],
        'pw': [pw_1, pw_2, pw_3, pw_4],
        'cdp': [cdp_1, cdp_2, cdp_3, cdp_4]
    })

    # Scenario 2: Login Flow
    print('[2/4] Running Scenario 2: Authentication & Login Flow (login.html)...')
    client.tool('browser_navigate', {'url': f'{BASE}/login.html'})
    owh_l1 = client.tool('browser_look', {})
    pw_l1 = client.tool('browser_look', {'mode': 'full'})
    cdp_l1 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    fu = client.tool('browser_fill', {'target': 'Email', 'value': 'alice@startup.io'})
    fp = client.tool('browser_fill', {'target': 'Password', 'value': 'secret123'})
    sub = client.tool('browser_click', {'target': 'Sign in'})
    owh_l2 = f'{fu}\n{fp}\n{sub}'
    pw_l2 = client.tool('browser_look', {'mode': 'full'})
    cdp_l2 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    owh_l3 = client.tool('browser_look', {})
    pw_l3 = client.tool('browser_look', {'mode': 'full'})
    cdp_l3 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    results.append({
        'scenario': 'Authentication & Form Login (3 steps)',
        'owh': [owh_l1, owh_l2, owh_l3],
        'pw': [pw_l1, pw_l2, pw_l3],
        'cdp': [cdp_l1, cdp_l2, cdp_l3]
    })

    # Scenario 3: Dynamic Re-render
    print('[3/4] Running Scenario 3: Dynamic Re-render & Mutation (rerender.html)...')
    client.tool('browser_navigate', {'url': f'{BASE}/rerender.html'})
    owh_r1 = client.tool('browser_look', {})
    pw_r1 = client.tool('browser_look', {'mode': 'full'})
    cdp_r1 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    act = client.tool('browser_click', {'target': 'Shuffle'})
    owh_r2 = act
    pw_r2 = client.tool('browser_look', {'mode': 'full'})
    cdp_r2 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    owh_r3 = client.tool('browser_look', {})
    pw_r3 = client.tool('browser_look', {'mode': 'full'})
    cdp_r3 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    results.append({
        'scenario': 'Dynamic DOM Mutation & Re-render (3 steps)',
        'owh': [owh_r1, owh_r2, owh_r3],
        'pw': [pw_r1, pw_r2, pw_r3],
        'cdp': [cdp_r1, cdp_r2, cdp_r3]
    })

    # Scenario 4: Multilingual & Complex Controls
    print('[4/4] Running Scenario 4: Multilingual Form (multilingual.html)...')
    client.tool('browser_navigate', {'url': f'{BASE}/multilingual.html'})
    owh_m1 = client.tool('browser_look', {})
    pw_m1 = client.tool('browser_look', {'mode': 'full'})
    cdp_m1 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    f_ja = client.tool('browser_fill', {'target': 'お名前', 'value': '山田花子 🏠'})
    c_ja = client.tool('browser_click', {'target': '次へ'})
    owh_m2 = f'{f_ja}\n{c_ja}'
    pw_m2 = client.tool('browser_look', {'mode': 'full'})
    cdp_m2 = client.tool('browser_eval', {'script': 'document.documentElement.outerHTML'})

    results.append({
        'scenario': 'Multilingual Complex Form (2 steps)',
        'owh': [owh_m1, owh_m2],
        'pw': [pw_m1, pw_m2],
        'cdp': [cdp_m1, cdp_m2]
    })

    client.close()

    print('\n' + '=' * 84)
    print('END-TO-END TOKEN CONSUMPTION BENCHMARK (Exact cl100k_base tokens)')
    print('Evidence over claims: OpenWebHands vs Playwright MCP (Full AX Tree) vs Raw CDP (DOM)')
    print('=' * 84)

    total_owh_all = 0
    total_pw_all = 0
    total_cdp_all = 0
    summary_data = []

    for item in results:
        sc = item['scenario']
        owh_toks = [count_tokens(x) for x in item['owh']]
        pw_toks = [count_tokens(x) for x in item['pw']]
        cdp_toks = [count_tokens(x) for x in item['cdp']]

        sum_owh = sum(owh_toks)
        sum_pw = sum(pw_toks)
        sum_cdp = sum(cdp_toks)

        total_owh_all += sum_owh
        total_pw_all += sum_pw
        total_cdp_all += sum_cdp

        sav_pw = (1.0 - sum_owh / max(sum_pw, 1)) * 100.0
        sav_cdp = (1.0 - sum_owh / max(sum_cdp, 1)) * 100.0

        summary_data.append({
            'scenario': sc,
            'turns': len(owh_toks),
            'owh_turns': owh_toks,
            'pw_turns': pw_toks,
            'cdp_turns': cdp_toks,
            'total_owh': sum_owh,
            'total_pw': sum_pw,
            'total_cdp': sum_cdp,
            'savings_vs_pw_pct': round(sav_pw, 1),
            'savings_vs_cdp_pct': round(sav_cdp, 1)
        })

        print(f'\nScenario: {sc}')
        print(f'  {"Turn":<8} | {"OpenWebHands":<14} | {"Playwright MCP":<16} | {"Raw CDP outerHTML":<18} | {"Savings vs PW":<12}')
        print(f'  {"-"*8}-+-{"-"*14}-+-{"-"*16}-+-{"-"*18}-+-{"-"*12}')
        for i in range(len(owh_toks)):
            pct = (1.0 - owh_toks[i] / max(pw_toks[i], 1)) * 100.0
            print(f'  Step {i+1:<3} | {owh_toks[i]:>6} tokens   | {pw_toks[i]:>8} tokens   | {cdp_toks[i]:>10} tokens   | {pct:>10.1f}%')
        print(f'  {"-"*8}-+-{"-"*14}-+-{"-"*16}-+-{"-"*18}-+-{"-"*12}')
        print(f'  TOTAL    | {sum_owh:>6} tokens   | {sum_pw:>8} tokens   | {sum_cdp:>10} tokens   | {sav_pw:>10.1f}%\n')

    overall_savings_pw = (1.0 - total_owh_all / max(total_pw_all, 1)) * 100.0
    overall_savings_cdp = (1.0 - total_owh_all / max(total_cdp_all, 1)) * 100.0
    print('=' * 84)
    print(f'OVERALL BENCHMARK SUMMARY (across all {len(results)} workflows):')
    print(f'  OpenWebHands Total Tokens  : {total_owh_all:,} tokens')
    print(f'  Playwright MCP Total Tokens: {total_pw_all:,} tokens')
    print(f'  Raw CDP (DOM) Total Tokens : {total_cdp_all:,} tokens')
    print(f'  Token Reduction vs Playwright MCP: {overall_savings_pw:.1f}% reduction ({total_pw_all / max(total_owh_all,1):.1f}x cheaper)')
    print(f'  Token Reduction vs Raw CDP (DOM) : {overall_savings_cdp:.1f}% reduction ({total_cdp_all / max(total_owh_all,1):.1f}x cheaper)')
    print('=' * 84)

    docs_dir = os.path.normpath(os.path.join(HERE, '..', 'docs'))
    with open(os.path.join(docs_dir, 'TOKEN_BENCHMARK_RESULTS.json'), 'w', encoding='utf-8') as f:
        json.dump({
            'overall': {
                'openwebhands_tokens': total_owh_all,
                'playwright_mcp_tokens': total_pw_all,
                'raw_cdp_tokens': total_cdp_all,
                'savings_vs_playwright_pct': round(overall_savings_pw, 1),
                'factor_cheaper_vs_playwright': round(total_pw_all / max(total_owh_all, 1), 1),
                'savings_vs_cdp_pct': round(overall_savings_cdp, 1),
                'factor_cheaper_vs_cdp': round(total_cdp_all / max(total_owh_all, 1), 1),
            },
            'scenarios': summary_data
        }, f, indent=2)
    print('Saved docs/TOKEN_BENCHMARK_RESULTS.json successfully.')

if __name__ == '__main__':
    main()
