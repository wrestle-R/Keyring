"""Exercise the installed stdio protocol. Print counts, never tool payloads."""
import json
import subprocess
import sys

server = subprocess.Popen(
    [sys.argv[1] if len(sys.argv) > 1 else "./keyring", "serve"],
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
)

def call(method, params, number=None):
    message = dict(jsonrpc="2.0", method=method, params=params)
    if number is not None:
        message["id"] = number
    print(json.dumps(message), file=server.stdin, flush=True)
    if number is None:
        return
    while line := server.stdout.readline():
        response = json.loads(line)
        if response.get("id") == number:
            assert "error" not in response and not response["result"].get("isError"), method
            return response["result"]
    raise RuntimeError("Unexpected end of stream")

try:
    call("initialize", dict(protocolVersion="2025-06-18", capabilities={},
                            clientInfo=dict(name="smoke", version="1")), 1)
    call("notifications/initialized", {})
    tools = {t["name"]: t for t in call("tools/list", {}, 2)["tools"]}
    assert set(tools) == {"open_keyring", "manage_credential", "github_repositories", "list_credentials"}
    uri = tools["open_keyring"]["_meta"]["ui"]["resourceUri"]
    asset = call("resources/read", {"uri": uri}, 3)["contents"][0]
    assert asset["mimeType"] == "text/html;profile=mcp-app"
    assert "<title>Keyring</title>" in asset["text"]
    result = call("tools/call", dict(name="open_keyring", arguments={}), 4)["structuredContent"]
    print("Dashboard ready.", len(result["entries"]), "saved and", len(result["sources"]), "linked.")
    if "--github" in sys.argv[2:]:
        data = call("tools/call", dict(name="github_repositories", arguments={}), 5)
        print("GitHub returned", len(data["structuredContent"]["names"]), "repository names.")
finally:
    server.stdin.close()
    server.wait(timeout=5)
