#!/usr/bin/env python3
"""Small JSON-RPC client for the CloudPSI MCP endpoint."""

from __future__ import annotations

import argparse
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, Optional


DEFAULT_MCP_PATH = "/api/v1/mcp?view=default"


def main() -> int:
    parser = argparse.ArgumentParser(description="Call the CloudPSI MCP JSON-RPC endpoint.")
    parser.add_argument("--url", default=os.environ.get("CLOUDPSI_MCP_URL"), help="Full MCP endpoint URL.")
    parser.add_argument("--base-url", default=os.environ.get("CLOUDPSI_BASE_URL"), help="CloudPSI app origin; the MCP path is appended.")
    parser.add_argument("--timeout", type=float, default=30.0, help="HTTP timeout in seconds.")

    subcommands = parser.add_subparsers(dest="command", required=True)
    subcommands.add_parser("initialize", help="Send MCP initialize.")
    subcommands.add_parser("tools", help="List CloudPSI MCP tools.")

    call_parser = subcommands.add_parser("call", help="Call an MCP tool.")
    call_parser.add_argument("name", help="Tool name.")
    call_parser.add_argument("arguments", nargs="?", default="{}", help="JSON object with tool arguments.")

    args = parser.parse_args()
    endpoint = resolve_endpoint(args.url, args.base_url)
    if not endpoint:
        print("CLOUDPSI_MCP_URL or CLOUDPSI_BASE_URL is required", file=sys.stderr)
        return 2

    if args.command == "initialize":
        payload = rpc_payload(1, "initialize", {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "cloudpsi_mcp.py", "version": "1.0.0"}})
    elif args.command == "tools":
        payload = rpc_payload(1, "tools/list")
    else:
        try:
            tool_args = json.loads(args.arguments)
        except json.JSONDecodeError as exc:
            print(f"invalid JSON arguments: {exc}", file=sys.stderr)
            return 2
        if not isinstance(tool_args, dict):
            print("tool arguments must be a JSON object", file=sys.stderr)
            return 2
        payload = rpc_payload(1, "tools/call", {"name": args.name, "arguments": tool_args})

    try:
        response = post_json(endpoint, payload, args.timeout)
    except urllib.error.HTTPError as exc:
        print(f"HTTP {exc.code}: {exc.read().decode('utf-8', errors='replace')}", file=sys.stderr)
        return 1
    except urllib.error.URLError as exc:
        print(f"request failed: {exc.reason}", file=sys.stderr)
        return 1

    print(json.dumps(response, ensure_ascii=False, indent=2, sort_keys=True))
    return 0 if "error" not in response else 1


def resolve_endpoint(url: Optional[str], base_url: Optional[str]) -> str:
    if url:
        return url.strip()
    if not base_url:
        return ""
    base = base_url.strip().rstrip("/")
    parsed = urllib.parse.urlsplit(base)
    if not parsed.scheme or not parsed.netloc:
        return ""
    return urllib.parse.urljoin(base + "/", DEFAULT_MCP_PATH.lstrip("/"))


def rpc_payload(request_id: int, method: str, params: Optional[Dict[str, Any]] = None) -> Dict[str, Any]:
    payload = {"jsonrpc": "2.0", "id": request_id, "method": method}
    if params is not None:
        payload["params"] = params
    return payload


def post_json(endpoint: str, payload: Dict[str, Any], timeout: float) -> Dict[str, Any]:
    body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    request = urllib.request.Request(
        endpoint,
        data=body,
        headers={"Content-Type": "application/json", "Accept": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=timeout) as response:
        raw = response.read()
    decoded = json.loads(raw.decode("utf-8"))
    if not isinstance(decoded, dict):
        raise ValueError("MCP response is not a JSON object")
    return decoded


if __name__ == "__main__":
    raise SystemExit(main())
