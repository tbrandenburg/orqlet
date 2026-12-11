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
	headers := a2aclient.ServiceParams{
		"Authorization":    {auth},
		a2a.SvcParamVersion: {"1.0"},
	}
	request := &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(prompt)),
		Config:  &a2a.SendMessageConfig{ReturnImmediately: true},
	}
	result, err := client.SendMessage(ctx, headers, request)
	if err != nil {
		t.Fatal(err)
	}
	task, ok := result.(*a2a.Task)
	if !ok || task == nil || task.ID == "" {
		t.Fatalf("expected a task, got %T", result)
	}
	id := task.ID

	for {
		task, err = client.GetTask(ctx, headers, &a2a.GetTaskRequest{ID: id})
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
	answer, ok := data["answer"].(string)
	if !ok {
		t.Fatal("expected a text answer")
	}
	if live {
		if !strings.Contains(answer, marker) {
			t.Fatalf("live inference did not return the expected marker: %q", answer)
		}
	} else if answer != "Orqlet received: "+prompt {
		t.Fatalf("unexpected output: %q", answer)
	}
}
