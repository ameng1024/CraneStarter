"""Exercise the external checker against an isolated loopback HTTP server."""
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import unittest


class Endpoint(BaseHTTPRequestHandler):
    def do_GET(self):
        status, data = self.server.response
        self.send_response(status)
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


class AvailabilityTest(unittest.TestCase):
    def test_only_report_transitions(self):
        with HTTPServer(("127.0.0.1", 0), Endpoint) as server, tempfile.TemporaryDirectory() as tmp:
            threading.Thread(target=server.serve_forever, daemon=True).start()
            self.addCleanup(server.shutdown)
            url = f"http://127.0.0.1:{server.server_port}/ready"
            script = Path(__file__).with_name("check-availability.py")

            def check(code, body):
                server.response = code, body
                return subprocess.check_output(
                    [sys.executable, str(script), url, str(Path(tmp) / "state")],
                    timeout=12, text=True,
                )

            ready = b'{"code":0,"data":{"status":"ready"}}'
            self.assertFalse(check(503, b""))
            self.assertFalse(check(200, ready))
            self.assertFalse(check(200, b"<html>error</html>"))
            self.assertFalse(check(200, b'{"code":500}'))
            self.assertIn("3 次检查失败", check(503, b""))
            self.assertFalse(check(503, b""))
            self.assertIn("已恢复", check(200, ready))
            self.assertFalse(check(200, ready))


if __name__ == "__main__":
    unittest.main()
