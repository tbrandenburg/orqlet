import json
import os
import uuid
from urllib.request import Request, urlopen

url = "http://127.0.0.1:8080/a2a/agents/orqlet"
headers = {"Authorization": "Bearer " + os.environ["ORQLET_API_KEY"], "A2A-Version": "1.0"}
with urlopen(Request(url + "/.well-known/agent-card.json", headers=headers), timeout=10) as response:
    card = json.load(response)
print("Agent Card modes", card["defaultOutputModes"], "streaming", card["capabilities"]["streaming"])
assert "text/plain" in card["defaultOutputModes"] and card["capabilities"]["streaming"]

def rpc(method, params, accept="application/json"):
    payload = {"jsonrpc": "2.0", "id": str(uuid.uuid4()), "method": method, "params": params}
    return urlopen(Request(url, json.dumps(payload).encode(),
                           {**headers, "Content-Type": "application/json", "Accept": accept}), timeout=240)

def answer(artifact):
    part, = artifact["parts"]
    assert part["mediaType"] == "text/plain" and part["text"].strip() and "data" not in part
    return part["text"]

prompt = "Use the shell tool to run exactly 'sleep 3 && ls' in the current directory. Do not print the listing in your reply. After it finishes reply with exactly ORQLET_STREAM_OK."
msg = {"role": "ROLE_USER", "messageId": str(uuid.uuid4()), "parts": [{"text": prompt}]}
running, finished, replies = set(), set(), []
state = None
with rpc("SendStreamingMessage", {"message": msg}, "text/event-stream") as response:
    assert response.headers.get_content_type() == "text/event-stream"
    for line in response:
        if not line.startswith(b"data:"):
            continue
        envelope = json.loads(line[5:])
        assert "error" not in envelope, envelope.get("error", {}).get("code")
        event = envelope["result"]
        if "task" in event:
            task_id = event["task"]["id"]
        if "statusUpdate" in event:
            status = event["statusUpdate"]["status"]
            state = status["state"]
            print("Status", state)
            for part in status.get("message", {}).get("parts", []):
                call = part.get("data", {}).get("toolCall")
                if call and not replies:
                    print("Tool", call.get("kind"), call["status"])
                    if call["status"] == "in_progress":
                        running.add(call["id"])
                    if call["status"] == "completed" and call["id"] in running:
                        finished.add(call["id"])
        if "artifactUpdate" in event:
            replies.append(answer(event["artifactUpdate"]["artifact"]))
            print("Received text/plain artifact")
assert state == "TASK_STATE_COMPLETED" and len(replies) == 1
with rpc("GetTask", {"id": task_id}) as response:
    task = json.load(response)["result"]
    artifact, = task["artifacts"]
    assert answer(artifact) == replies[0]
print("GetTask matches streamed reply. Matched tool calls:", len(finished))
assert "ORQLET_STREAM_OK" in replies[0] and finished
