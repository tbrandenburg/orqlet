package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
)

// Exercise the real managed OpenCode DAG, not the deterministic fixture.
func TestOrqletConversation(t *testing.T) {
	if os.Getenv("ORQLET_LIVE_CONVERSATION") != "1" {
		t.Skip("requires live OpenCode inference and the deployment container")
	}
	key, otherKey, admin := os.Getenv("ORQLET_API_KEY"), os.Getenv("ORQLET_SECOND_API_KEY"), os.Getenv("ORQLET_ADMIN_TOKEN")
	if key == "" || otherKey == "" || admin == "" {
		t.Fatal("requires two A2A service accounts and a test-only admin token")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Minute)
	defer cancel()
	const base = "http://127.0.0.1:8080"
	client := a2aclient.NewJSONRPCTransport(base+"/a2a/agents/orqlet", nil)
	defer client.Destroy()
	headers := func(key string) a2aclient.ServiceParams {
		return a2aclient.ServiceParams{"Authorization": {"Bearer " + key}, a2a.SvcParamVersion: {"1.0"}}
	}
	submit := func(key, contextID, prompt string) *a2a.Task {
		t.Helper()
		message := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(prompt))
		message.ContextID = contextID
		result, err := client.SendMessage(ctx, headers(key), &a2a.SendMessageRequest{
			Message: message, Config: &a2a.SendMessageConfig{ReturnImmediately: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		task, ok := result.(*a2a.Task)
		if !ok || task == nil || task.ID == "" || task.ContextID == "" || (contextID != "" && task.ContextID != contextID) {
			t.Fatal("invalid admitted task or context")
		}
		return task
	}
	await := func(key string, admitted *a2a.Task) *a2a.Task {
		t.Helper()
		for {
			task, err := client.GetTask(ctx, headers(key), &a2a.GetTaskRequest{ID: admitted.ID})
			if err != nil {
				t.Fatal(err)
			}
			if task == nil || task.ID != admitted.ID || task.ContextID != admitted.ContextID {
				t.Fatal("task or context changed")
			}
			if task.Status.State.Terminal() {
				return task
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(time.Second):
			}
		}
	}
	answer := func(task *a2a.Task) string {
		t.Helper()
		if task.Status.State != a2a.TaskStateCompleted || len(task.Artifacts) != 1 || task.Artifacts[0] == nil ||
			len(task.Artifacts[0].Parts) != 1 || task.Artifacts[0].Parts[0] == nil {
			t.Fatalf("task %s did not complete with one output: %s", task.ID, task.Status.State)
		}
		data, ok := task.Artifacts[0].Parts[0].Data().(map[string]any)
		if !ok {
			t.Fatal("expected output object")
		}
		text, ok := data["answer"].(string)
		if !ok || text == "" {
			t.Fatal("expected nonempty answer")
		}
		return text
	}
	// Use the supported Dagu administration API only in CI to independently
	// inspect the provider session. A2A callers never receive this credential.
	request := func(method string, id a2a.TaskID, wantStatus int) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, base+"/api/v1/dag-runs/orqlet/"+string(id), nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+admin)
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != wantStatus {
			resp.Body.Close()
			t.Fatalf("Dagu %s run %s: got HTTP %d, want %d", method, id, resp.StatusCode, wantStatus)
		}
		return resp
	}
	session := func(task *a2a.Task) string {
		t.Helper()
		resp := request(http.MethodGet, task.ID, http.StatusOK)
		defer resp.Body.Close()
		var details struct {
			Run struct {
				Nodes []struct {
					Step struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"step"`
					AgentSession struct {
						ID string `json:"sessionId"`
					} `json:"agentSession"`
				} `json:"nodes"`
			} `json:"dagRunDetails"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
			t.Fatal(err)
		}
		for _, n := range details.Run.Nodes {
			if (n.Step.ID == "reply" || n.Step.Name == "reply") && n.AgentSession.ID != "" {
				return n.AgentSession.ID
			}
		}
		t.Fatalf("no managed OpenCode session in task %s", task.ID)
		return ""
	}
	marker := "ORQLET-" + a2a.NewMessageID()
	first := await(key, submit(key, "", "Remember this exact code for later: "+marker+". Reply OK only. Do not use any tools."))
	answer(first)
	originalSession := session(first)
	const recall = "What exact code did I ask you to remember? Reply with the code only, or UNKNOWN if you were not given one. Do not use any tools."
	assertRecall := func(task *a2a.Task) {
		t.Helper()
		if task.ID == first.ID || task.ContextID != first.ContextID || !strings.Contains(answer(task), marker) || session(task) != originalSession {
			t.Fatal("follow-up did not recall the first turn in its original native session")
		}
	}
	assertRecall(await(key, submit(key, first.ContextID, recall)))
	for _, test := range []struct{ key, context string }{{key, ""}, {otherKey, first.ContextID}} {
		isolated := await(test.key, submit(test.key, test.context, recall))
		if strings.Contains(answer(isolated), marker) || session(isolated) == originalSession {
			t.Fatal("unrelated context or authenticated subject received the original conversation")
		}
	}
	// Replace compute, not the named volume, then admit two turns before polling.
	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "up", "--no-build", "--pull", "never", "--force-recreate", "-d")
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("recreate: %v: %s", err, out)
	}
	for deadline := time.Now().Add(time.Minute); ; {
		resp, err := (&http.Client{Timeout: 3 * time.Second}).Get(base + "/")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("replacement container did not become ready")
		}
		time.Sleep(time.Second)
	}
	a := submit(key, first.ContextID, recall)
	b := submit(key, first.ContextID, recall)
	if a.ID == b.ID {
		t.Fatal("concurrent messages must be distinct tasks")
	}
	assertRecall(await(key, a))
	assertRecall(await(key, b))

	// Exercise the native deletion endpoint after all turns have completed.
	// The surviving references must never silently open a replacement session.
	request(http.MethodDelete, first.ID, http.StatusNoContent).Body.Close()
	request(http.MethodGet, first.ID, http.StatusNotFound).Body.Close()
	expired := await(key, submit(key, first.ContextID, recall))
	if expired.Status.State != a2a.TaskStateFailed {
		t.Fatalf("expired conversation should fail, got %s", expired.Status.State)
	}
}
