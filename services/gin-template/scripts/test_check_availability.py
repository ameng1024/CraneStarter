"""Exercise the external checker against an isolated loopback HTTP server."""
from contextlib import redirect_stderr, redirect_stdout
from http.server import BaseHTTPRequestHandler, HTTPServer
import importlib.util
import io
from pathlib import Path
import sys
import tempfile
import threading
import unittest
from unittest import mock

SCRIPT = Path(__file__).with_name("check-availability.py")
SPEC = importlib.util.spec_from_file_location("check_availability", SCRIPT)
checker = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checker)


class Endpoint(BaseHTTPRequestHandler):
    def do_GET(self):
        self.server.hits += 1
        if self.server.redirect:
            target, self.server.redirect = self.server.redirect, ""
            self.send_response(302)
            self.send_header("Location", target)
            self.end_headers()
            return
        status, data = self.server.response
        self.send_response(status)
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


def start_server(test):
    server = HTTPServer(("127.0.0.1", 0), Endpoint)
    server.response, server.redirect, server.hits = 503, b"", 0
    threading.Thread(target=server.serve_forever, daemon=True).start()
    test.addCleanup(server.server_close)
    test.addCleanup(server.shutdown)
    return server


def temp_dir(test):
    tmp = tempfile.TemporaryDirectory()
    test.addCleanup(tmp.cleanup)
    return Path(tmp.name)


class AvailabilityTest(unittest.TestCase):
    def run_checker(self, *arguments):
        """Call the script's entry point in this process and return what it printed."""
        out = io.StringIO()
        with mock.patch.object(sys, "argv", [str(SCRIPT), *arguments]), redirect_stdout(out):
            checker.main()
        return out.getvalue()

    def test_only_report_transitions(self):
        server, state = start_server(self), temp_dir(self) / "state"
        url = f"http://127.0.0.1:{server.server_port}/ready"

        def check(code, body):
            server.response = code, body
            return self.run_checker("--allow-private", url, str(state))

        ready = b'{"code":0,"data":{"status":"ready"}}'
        self.assertFalse(check(503, b""))
        self.assertFalse(check(200, ready))
        self.assertFalse(check(200, b"<html>error</html>"))
        self.assertFalse(check(200, b'{"code":500}'))
        self.assertIn("3 次检查失败", check(503, b""))
        self.assertFalse(check(503, b""))
        self.assertIn("已恢复", check(200, ready))
        self.assertFalse(check(200, ready))

    def test_refuses_non_public_targets_without_opt_in(self):
        state = temp_dir(self) / "state"
        for target in ("http://127.0.0.1:9/ready", "http://localhost/ready", "file:///etc/hosts"):
            with self.subTest(target=target):
                err = io.StringIO()
                argv = [str(SCRIPT), target, str(state)]
                with mock.patch.object(sys, "argv", argv), redirect_stderr(err):
                    with self.assertRaises(SystemExit) as stopped:
                        checker.main()
                self.assertEqual(stopped.exception.code, 2)
                self.assertIn("监测地址", err.getvalue())
                self.assertFalse(state.exists())

    def test_redirects_are_checked_too(self):
        server = start_server(self)
        base = f"http://127.0.0.1:{server.server_port}"
        server.response, server.redirect = (200, b'{"code":0,"data":{"status":"ready"}}'), f"{base}/other"
        with self.assertRaises(ValueError):
            checker.opener(False).open(f"{base}/ready", timeout=8)
        self.assertEqual(server.hits, 1)
        server.redirect = f"{base}/other"
        with checker.opener(True).open(f"{base}/ready", timeout=8) as response:
            self.assertEqual(response.status, 200)
        self.assertEqual(server.hits, 3)


if __name__ == "__main__":
    unittest.main()
