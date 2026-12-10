package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type testBearer string

func (b testBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(req)
}

func TestMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	key := os.Getenv("ORQLET_MCP_KEY")
	if key == "" {
		t.Fatal("ORQLET_MCP_KEY is required")
	}
	connect := func(key string) (*mcp.ClientSession, error) {
		client := mcp.NewClient(&mcp.Implementation{Name: "orqlet-ci", Version: "0.1.0"}, nil)
		return client.Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint: "http://127.0.0.1:8080/mcp",
			HTTPClient: &http.Client{Transport: testBearer(key), Timeout: 10*time.Second},
			DisableStandaloneSSE: true,
			MaxRetries: -1,
		}, nil)
	}
	session, err := connect(key)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundRead := false
	for _, tool := range tools.Tools {
		if tool.Name == "dagu_read" {
			foundRead = true
		}
	}
	if !foundRead {
		t.Fatal("native workflow read tool missing")
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "dagu_read", Arguments: map[string]any{"target": "dags"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.IsError {
		t.Fatalf("workflow listing failed: %+v", result)
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Data struct {
			Items []struct {
				Name string `json:"name"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, workflow := range data.Data.Items {
		if workflow.Name == "orqlet" {
			found = true
		}
	}
	if !found {
		t.Fatal("Orqlet workflow was not listed")
	}

	// The A2A-only key must not gain access to MCP.
	wrong, err := connect(os.Getenv("ORQLET_API_KEY"))
	if err == nil {
		wrong.Close()
		t.Fatal("A2A-only key accepted by MCP")
	}
}

func TestMCPKeyCannotAccessA2A(t *testing.T) {
	client := &http.Client{Timeout: 5*time.Second}
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:8080/a2a/agents/orqlet/.well-known/agent-card.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("ORQLET_MCP_KEY"))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("MCP-only key returned %d on A2A, want 401", resp.StatusCode)
	}
}

