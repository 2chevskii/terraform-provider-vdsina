"""Verify create, resize, refresh and destroy of a managed server via the CLI."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


def main():
    cli, binary_dir = sys.argv[1:]
    creates, updates = [], []
    server = {}

    class Handler(BaseHTTPRequestHandler):
        def reply(self, data=None, code=200):
            self.send_response(code)
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "data": data}).encode())

        def body(self):
            return json.loads(self.rfile.read(int(self.headers["Content-Length"])))

        def do_GET(self):
            assert self.path == "/server/42"
            self.reply(server, 200 if server else 404)

        def do_POST(self):
            assert self.path == "/server"
            creates.append(self.body())
            server.update(id=42, name="assigned", status="active", datacenter={"id": 1},
                          autoprolong=True, autorun=True, reserve_ip=False, data={"cpu": {"value": 2}})
            server["server-plan"] = {"id": 7}
            self.reply({"id": 42}, 202)

        def do_PUT(self):
            body = self.body()
            updates.append((self.path, body))
            if self.path == "/server.plan/42":
                server["server-plan"]["id"] = body["server-plan"]
                server["data"]["cpu"]["value"] = body["cpu"]
            else:
                assert self.path == "/server/42" and body["name"] == "assigned"
                for flag in ("autoprolong", "autorun", "reserve_ip"):
                    if flag in body:
                        server[flag] = body[flag] == "1"
            self.reply(code=202)

        def do_DELETE(self):
            assert self.path == "/server/42"
            server.clear()
            self.reply(code=202)

        def log_message(self, *args):
            pass

    with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as http, tempfile.TemporaryDirectory() as work:
        threading.Thread(target=http.serve_forever, daemon=True).start()
        directory = Path(work)
        rc = directory / "cli.rc"
        rc.write_text('provider_installation { dev_overrides { "2chevskii/vdsina" = '
                      + json.dumps(str(Path(binary_dir).resolve())) + ' } }')
        env = dict(os.environ, TF_CLI_CONFIG_FILE=str(rc), CHECKPOINT_DISABLE="1")
        args = dict(datacenter=1, server_plan=7, ip4=False, schedule=False, ip_reserve=9,
                    cpu=2, autorun=False, reserve_ip=True, autoprolong=False)
        config = {"terraform": {"required_providers": {"vdsina": {"source": "2chevskii/vdsina"}}},
                  "provider": {"vdsina": {"api_token": "offline", "base_url": f"http://127.0.0.1:{http.server_port}"}},
                  "resource": {"vdsina_server": {"check": args}}}

        def run(*cmd):
            (directory / "main.tf.json").write_text(json.dumps(config))
            result = subprocess.run([cli, *cmd], cwd=work, env=env, text=True, capture_output=True, timeout=90)
            if result.returncode:
                raise RuntimeError(result.stdout + result.stderr)

        run("apply", "-auto-approve")
        assert creates == [{"datacenter": 1, "server-plan": 7, "cpu": 2, "ip4": "0", "schedule": "0", "ip-reserve": 9}], creates
        assert updates == [("/server/42", {"name": "assigned", "reserve_ip": "1", "autorun": "0", "autoprolong": "0"})], updates
        args.update(cpu=4, server_plan=8)
        run("apply", "-auto-approve")
        assert len(creates) == 1 and updates[-1] == ("/server.plan/42", {"server-plan": 8, "cpu": 4}), updates
        run("plan", "-detailed-exitcode")
        run("destroy", "-auto-approve")
        assert not server
        http.shutdown()
    print("Verified managed server lifecycle")


if __name__ == "__main__":
    main()
