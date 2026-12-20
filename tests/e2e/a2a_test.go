package e2e

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
	"github.com/a2aproject/a2a-go/v2/a2aclient/agentcard"
)

func TestOrqlet(t *testing.T) {
	live := os.Getenv("ORQLET_LIVE_INFERENCE") == "1"
	timeout := 90 * time.Second
	if live {
		timeout = 4 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	const endpoint = "http://127.0.0.1:8080/a2a/agents/orqlet"
	prompt := "Hello from CI"
	const marker = "ORQLET_INFERENCE_OK"
	if live {
		prompt = "Reply with exactly this text and nothing else: " + marker
	}
	key := os.Getenv("ORQLET_API_KEY")
	if key == "" {
		t.Fatal("ORQLET_API_KEY is required")
	}
	auth := "Bearer " + key

	card, err := agentcard.DefaultResolver.Resolve(ctx, endpoint+"/.well-known/agent-card.json",
		agentcard.WithRequestHeader("Authorization", auth))
	if err != nil {
		t.Fatal(err)
	}
	if card.Name != "Orqlet" {
		t.Fatalf("unexpected agent name: %q", card.Name)
	}
	if len(card.SupportedInterfaces) != 1 || card.SupportedInterfaces[0] == nil {
		t.Fatal("expected one advertised interface")
	}
	iface := card.SupportedInterfaces[0]
	if iface.URL != endpoint || iface.ProtocolVersion != "1.0" || iface.ProtocolBinding != a2a.TransportProtocolJSONRPC {
		t.Fatalf("unexpected advertised interface: %+v", iface)
	}

	client := a2aclient.NewJSONRPCTransport(iface.URL, nil)
	defer client.Destroy()
	headers := func(key string) a2aclient.ServiceParams {
		return a2aclient.ServiceParams{
			"Authorization":     {"Bearer " + key},
			a2a.SvcParamVersion: {"1.0"},
		}
	}
	submit := func(key, text, contextID string) *a2a.Task {
		t.Helper()
		message := a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(text))
		message.ContextID = contextID
		request := &a2a.SendMessageRequest{
			Message: message,
			Config:  &a2a.SendMessageConfig{ReturnImmediately: true},
		}
		result, err := client.SendMessage(ctx, headers(key), request)
		if err != nil {
			t.Fatal(err)
		}
		task, ok := result.(*a2a.Task)
		if !ok || task == nil || task.ID == "" {
			t.Fatalf("expected a task, got %T", result)
		}
		if task.ContextID == "" || (contextID != "" && task.ContextID != contextID) {
			t.Fatal("SendMessage returned the wrong context ID")
		}
		return task
	}
	await := func(key string, admitted *a2a.Task) (*a2a.Task, map[string]any) {
		t.Helper()
		id, admittedContext := admitted.ID, admitted.ContextID
		var task *a2a.Task
		for {
			var err error
			task, err = client.GetTask(ctx, headers(key), &a2a.GetTaskRequest{ID: id})
			if err != nil {
				t.Fatal(err)
			}
			if task == nil || task.ID != id {
				t.Fatal("GetTask returned the wrong task")
			}
			if task.Status.State.Terminal() {
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(time.Second):
			}
		}
		if task.ContextID != admittedContext {
			t.Fatalf("GetTask changed the admitted context: got %q, want %q", task.ContextID, admittedContext)
		}
		if task.Status.State != a2a.TaskStateCompleted {
			t.Fatalf("task ended in %s", task.Status.State)
		}
		if len(task.Artifacts) != 1 || task.Artifacts[0] == nil ||
			len(task.Artifacts[0].Parts) != 1 || task.Artifacts[0].Parts[0] == nil {
			t.Fatal("expected one output artifact with one part")
		}
		part := task.Artifacts[0].Parts[0]
		data, ok := part.Data().(map[string]any)
		if !ok {
			t.Fatal("expected an output object")
		}
		return task, data
	}

	send := func(key, prompt, contextID string) (*a2a.Task, map[string]any) {
		t.Helper()
		return await(key, submit(key, prompt, contextID))
	}

	first, data := send(key, prompt, "")
	answer, ok := data["answer"].(string)
	if !ok {
		t.Fatal("expected a text answer")
	}
	if live {
		if !strings.Contains(answer, marker) {
			t.Fatalf("live inference did not return the expected marker: %q", answer)
		}
		if len(data) != 1 {
			t.Fatal("production A2A output must contain only answer")
		}
		return
	}
	if answer != "Orqlet received: "+prompt {
		t.Fatalf("unexpected output: %q", answer)
	}

	// The deterministic fixture exercises exactly the state lookup and save
	// actions of the production DAG, with a run ID in place of an ACP session.
	assertContext := func(task *a2a.Task, data map[string]any, want string) {
		t.Helper()
		if task.ContextID != want || data["context_env"] != want || data["context_ref"] != want {
			t.Fatalf("context propagation mismatch: task=%q env=%v ref=%v want=%q",
				task.ContextID, data["context_env"], data["context_ref"], want)
		}
	}
	assertSession := func(data map[string]any, previous, current string) {
		t.Helper()
		if data["previous_session"] != previous || data["session_id"] != current {
			t.Fatalf("state mapping mismatch: previous=%v session=%v", data["previous_session"], data["session_id"])
		}
	}
	assertContext(first, data, string(first.ID))
	assertSession(data, "", string(first.ID))

	followup, data := send(key, "Follow-up from CI", first.ContextID)
	if followup.ID == first.ID {
		t.Fatal("follow-up must have its own task")
	}
	assertContext(followup, data, first.ContextID)
	assertSession(data, string(first.ID), string(first.ID))
	if data["answer"] != "Orqlet received: Follow-up from CI" {
		t.Fatal("follow-up did not execute its own prompt")
	}

	fresh, data := send(key, "New context from CI", "")
	if fresh.ID == first.ID || fresh.ID == followup.ID || fresh.ContextID == first.ContextID {
		t.Fatal("new conversation must have its own task and context")
	}
	assertContext(fresh, data, string(fresh.ID))
	assertSession(data, "", string(fresh.ID))

	otherKey := os.Getenv("ORQLET_SECOND_API_KEY")
	if otherKey == "" {
		t.Fatal("ORQLET_SECOND_API_KEY must identify a different service account")
	}
	isolated, data := send(otherKey, "Other subject", first.ContextID)
	assertContext(isolated, data, first.ContextID)
	assertSession(data, "", string(isolated.ID))
	if isolated.ID == first.ID {
		t.Fatal("unrelated subject must not reuse the original task")
	}
	_, data = send(key, "Original subject again", first.ContextID)
	assertSession(data, string(first.ID), string(first.ID))

	// The first task ID is both the context and the fixture session ID.
	if path := os.Getenv("ORQLET_SAVE_CONTEXT"); path != "" {
		if err := os.WriteFile(path, []byte(first.ContextID), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if original := os.Getenv("ORQLET_RESUME_CONTEXT"); original != "" {
		resumed, data := send(key, "After rotation", original)
		assertContext(resumed, data, original)
		assertSession(data, original, original)
	}

	// Admit two messages for a previously unseen context before waiting for
	// either result. Regardless of execution order, only one session is made.
	newContext := "concurrent-" + string(a2a.NewMessageID())
	a := submit(key, "Concurrent first message", newContext)
	b := submit(key, "Concurrent second message", newContext)
	if a.ID == b.ID {
		t.Fatal("concurrent messages must be distinct tasks")
	}
	_, aData := await(key, a)
	_, bData := await(key, b)
	if aData["previous_session"] == "" {
		assertSession(aData, "", string(a.ID))
		assertSession(bData, string(a.ID), string(a.ID))
	} else {
		assertSession(bData, "", string(b.ID))
		assertSession(aData, string(b.ID), string(b.ID))
	}
}
