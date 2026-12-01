"""Exercise the provider binary via Terraform/OpenTofu against a loopback API.

Usage: python3 tests/api_contract.py CLI DIRECTORY_CONTAINING_PROVIDER_BINARY
Requires PyYAML. No cloud credentials or remote registry required.
"""
import collections
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qsl, urlsplit

import yaml

ROOT = Path(__file__).resolve().parents[1]
spec = yaml.safe_load((ROOT / "internal/operations/testdata/openapi.yaml").read_text())


def name(key):
    if key == "count":
        return "address_count"
    return re.sub(r"(?<=[a-z0-9])(?=[A-Z])", "_", key.replace("-", "_")).lower()


def sample(field):
    if "enum" in field:
        return field["enum"][0]
    if field.get("pattern"):
        return "a" * 32
    return {"integer": 3, "string": "example", "number": 123.45, "array": [3, 5]}[field["type"]]


def signature(method, path, query, body):
    return json.dumps([method.upper(), path, query, body], sort_keys=True)


def fixtures(config):
    expected = {}
    for path, methods in spec["paths"].items():
        for method, op in methods.items():
            if op.get("deprecated"):
                assert path == "/auth"
                continue
            shape = op.get("requestBody", {}).get("content", {}).get("application/json", {}).get("schema", {})
            variants = [("", shape)]
            if "oneOf" in shape:
                variants = [(k, spec["components"]["schemas"][v.split("/")[-1]])
                            for k, v in shape["discriminator"]["mapping"].items()]
            for variant, schema in variants:
                label = "vdsina_api_" + name(op["operationId"])
                if variant:
                    label += "_" + variant
                args, query = {}, {}
                wire_path = path
                for param in op.get("parameters", []):
                    key = param["name"]
                    value = sample(param["schema"])
                    args[name(key)] = value
                    if param["in"] == "path":
                        wire_path = re.sub(r"\{[^}]+\}", str(value), wire_path)
                    else:
                        query[key] = str(value)
                body = {}
                for key, prop in schema.get("properties", {}).items():
                    value = sample(prop)
                    if key == "hour":
                        value = 0
                    body[key] = value
                    args[name(key)] = value
                group = "data" if method == "get" else "resource"
                config[group][label] = {"check": args}
                expected[signature(method, "/v1" + wire_path, query, body or None)] = label
    return expected


def main():
    cli, binary_dir = sys.argv[1:]
    config = {"data": {}, "resource": {}, "terraform": {"required_providers": {
        "vdsina": {"source": "2chevskii/vdsina"}}}}
    expected = fixtures(config)
    calls = collections.Counter()
    errors = []

    class Handler(BaseHTTPRequestHandler):
        def handle_api(self):
            route = urlsplit(self.path)
            raw = self.rfile.read(int(self.headers.get("Content-Length", 0)))
            key = signature(self.command, route.path, dict(parse_qsl(route.query)), json.loads(raw) if raw else None)
            if key not in expected or self.headers.get("Authorization") != "Bearer offline":
                errors.append(key)
                self.send_error(400)
                return
            label = expected[key]
            calls[label] += 1
            self.send_response(200 if self.command == "GET" else 202)
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "data": {"marker": label}}).encode())

        do_GET = do_POST = do_PUT = do_DELETE = handle_api

        def log_message(self, *args):
            pass

    with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server, tempfile.TemporaryDirectory() as work:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        config["provider"] = {"vdsina": {"api_token": "offline", "base_url": f"http://127.0.0.1:{server.server_port}/v1"}}
        directory = Path(work)
        (directory / "main.tf.json").write_text(json.dumps(config))
        rc = directory / "cli.rc"
        rc.write_text('provider_installation { dev_overrides { "2chevskii/vdsina" = '
                      + json.dumps(str(Path(binary_dir).resolve())) + ' } }')
        env = dict(os.environ, TF_CLI_CONFIG_FILE=str(rc), CHECKPOINT_DISABLE="1")

        def run(*args):
            result = subprocess.run([cli, *args], cwd=work, env=env, text=True, capture_output=True)
            if result.returncode:
                raise RuntimeError(f"{result.stderr}\nUnexpected requests: {errors}")

        run("apply", "-auto-approve", "-no-color")
        state = json.loads((directory / "terraform.tfstate").read_text())
        assert len(state["resources"]) == len(expected) == 77
        for entry in state["resources"]:
            response = json.loads(entry["instances"][0]["attributes"]["response_json"])
            assert response["data"]["marker"] == entry["type"]
        run("plan", "-detailed-exitcode", "-no-color")
        run("destroy", "-auto-approve", "-no-color")
        assert not errors, errors
        for label in config["resource"]:
            assert calls[label] == 1, (label, calls[label])
        server.shutdown()
    print("Verified 75 API operations, including all three schedule shapes")


if __name__ == "__main__":
    main()
