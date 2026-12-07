"""Tiny mock of the API used by CI to run the tools without the stack."""
import json
from http.server import BaseHTTPRequestHandler, HTTPServer


class H(BaseHTTPRequestHandler):
    def _send(self, code, body):
        data = json.dumps(body).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self._send(200, [{"id": 1, "name": "api", "env": "ci", "last_seen": "now"}])

    def do_POST(self):
        self._send(202, {"workflow_id": "BackupPostgres-1", "run_id": "run-1"})

    def log_message(self, *a):
        pass


HTTPServer(("127.0.0.1", 18999), H).serve_forever()
