"""Rebuild the API catalog and HCL reference from the pinned VDSina OpenAPI file."""

import json
import re
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent
spec = yaml.safe_load((HERE / "testdata/openapi.yaml").read_text())


def hcl_name(name):
    snake = re.sub(r"([a-z0-9])([A-Z])", r"\1_\2", name).lower().replace("-", "_")
    return "address_count" if snake == "count" else snake


def field(key, location, schema, required, description):
    kind = schema["type"]
    if kind == "array":
        assert schema["items"]["type"] == "integer"
        kind = "integers"
    return {
        "key": key, "name": hcl_name(key), "location": location, "kind": kind,
        "required": required, "description": description,
        **{k: schema[k] for k in ("enum", "minimum", "maximum", "pattern") if k in schema},
    }


def operations():
    for path, methods in spec["paths"].items():
        for method, op in methods.items():
            if (method, path) == ("post", "/auth"):
                assert op["deprecated"] and "REMOVED FROM PRODUCTION" in op["description"]
                continue
            parameters = [
                field(p["name"], p["in"], p["schema"], p.get("required", False), p["description"])
                for p in op.get("parameters", [])
            ]
            body = op.get("requestBody", {}).get("content", {}).get("application/json", {}).get("schema", {})
            variants = [("", body)]
            if "oneOf" in body:
                variants = [
                    ("_" + variant, spec["components"]["schemas"][ref.split("/")[-1]])
                    for variant, ref in body["discriminator"]["mapping"].items()
                ]
            for suffix, shape in variants:
                fields = parameters + [
                    field(k, "body", v, k in shape.get("required", []), v.get("description", ""))
                    for k, v in shape.get("properties", {}).items()
                ]
                yield {
                    "name": "vdsina_api_" + hcl_name(op["operationId"]) + suffix,
                    "method": method.upper(), "path": path, "summary": op["summary"],
                    "fields": fields,
                }


catalog = list(operations())
(HERE / "catalog.json").write_text(json.dumps(catalog, indent=2) + "\n")
header = """# VDSina public API operations

The catalog follows [VDSina OpenAPI 1.4.0](https://userapi.vdsina.com/openapi.yaml).
GET operations are data sources. Writes are action resources: creation sends one
request and stores the API acknowledgement. Refresh and destroy only retain or
forget that acknowledgement. Changing an input or replacing the action submits
a new request. For example, replacing an order can create another paid service.
Use the ordinary managed resources when Terraform should own the remote lifecycle.
After a transport failure, check remote state before retrying a mutation.

Every entry exports `response_json`, the complete JSON response including any
service ID, payment link or token. Use `jsondecode(...response_json).data`.
Responses are marked sensitive and are stored in Terraform state. A 202 response
means queued. Use the corresponding GET data source to observe service state.
The provider uses bearer authentication. VDSina documents POST /auth as removed
from production. POST /register requires an existing partner token and code.

Use the attribute names below; required inputs are in **bold**. Backup schedules
have one action per documented shape; pass the matching day/week/month type.
Omitting type from delete_backup_schedule deletes all schedules for the service.
For update/delete PTR use the PTR record ID; list/create take the IP pool ID.

| Terraform type | HTTP operation | Inputs |
|---|---|---|
"""
rows = []
for op in catalog:
    inputs = []
    for f in op["fields"]:
        label = f"`{f['name']}`"
        inputs.append(f"**{label}**" if f["required"] else label)
    rows.append(f"| `{op['name']}` | `{op['method']} {op['path']}` | {', '.join(inputs)} |")
(HERE.parents[1] / "docs/api-operations.md").write_text(header + "\n".join(rows) + "\n")
