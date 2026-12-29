import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from openwebhands import Browser, OpenWebHandsError

TOKEN = 'x' * 64

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        status = 200 if self.headers.get('Authorization') == 'Bearer ' + TOKEN else 401
        self.send_response(status)
        self.send_header('Content-Type','application/json')
        self.end_headers()
        self.wfile.write(json.dumps({'status':'ok'} if status==200 else {'error':'auth required'}).encode())
    def log_message(self, *_): pass

class AuthenticationTests(unittest.TestCase):
    def test_authenticated_health(self):
        server=ThreadingHTTPServer(('127.0.0.1',0),Handler)
        thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
        try:
            url=f'http://127.0.0.1:{server.server_port}'
            self.assertEqual(Browser(url,start=False,token=TOKEN).health()['status'],'ok')
            for token in ('','wrong'):
                with self.assertRaises(OpenWebHandsError) as cm:
                    Browser(url,start=True,token=token).health()
                self.assertEqual(cm.exception.status,401)
        finally:
            server.shutdown();server.server_close();thread.join()
    def test_plaintext_remote_credentials_rejected(self):
        with self.assertRaises(ValueError): Browser('http://example.com',token=TOKEN)

if __name__ == '__main__': unittest.main()
