#!/usr/bin/env python3
"""Fetch the Omada northbound OpenAPI spec and write it as JSON.

TP-Link publishes the spec on its docs site, one bundle per controller type
and version. The bundle wraps the OpenAPI document in an envelope:
{"code": "OK", "data": {...}}. This script writes only the document.
"""
import json
import sys
import urllib.request

# Omada Cloud-Based Controller (Standard), latest stable version. The index of
# all bundles is https://omada-northbound-docs.tplinkcloud.com/llms.txt
DEFAULT_URL = (
    "https://omada-northbound-docs.tplinkcloud.com"
    "/api/documents/by-doc/doc_cbc_network_6.3.0/openapi-bundle.json"
)


def main():
    url = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_URL
    out = sys.argv[2] if len(sys.argv) > 2 else "api-docs.json"
    req = urllib.request.Request(url, headers={"User-Agent": "omada-gen/1.0"})
    with urllib.request.urlopen(req) as resp:
        if resp.status != 200:
            print(f"error: expected HTTP 200, got {resp.status}", file=sys.stderr)
            return 1
        body = json.load(resp)
    if body.get("code") != "OK" or not isinstance(body.get("data"), dict):
        print(f"error: unexpected bundle envelope, code={body.get('code')!r}", file=sys.stderr)
        return 1
    spec = body["data"]
    if "openapi" not in spec or "paths" not in spec:
        print("error: bundle data is not an OpenAPI document", file=sys.stderr)
        return 1
    data = json.dumps(spec, ensure_ascii=False, sort_keys=True, indent=1).encode("utf-8")
    with open(out, "wb") as f:
        f.write(data)
    print(f"wrote {len(data)} bytes ({len(spec['paths'])} paths) to {out}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
