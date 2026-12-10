package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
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
	info := session.InitializeResult()
	if info == nil || info.ServerInfo == nil || info.ServerInfo.Name != "orqlet" {
		t.Fatal("unexpected MCP server identity")
	}
	if want := os.Getenv("ORQLET_VERSION"); want != "" && info.ServerInfo.Version != want {
		t.Fatalf("MCP server version = %q, want %q", info.ServerInfo.Version, want)
	}
	assertUnbranded(t, info)

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "list_workflows" {
		t.Fatalf("unexpected public tools: %+v", tools.Tools)
	}
	assertUnbranded(t, tools)
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_workflows", Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.IsError {
		t.Fatalf("list_workflows failed: %+v", result)
	}
	assertUnbranded(t, result)
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Workflows []struct {
			Name string `json:"name"`
		} `json:"workflows"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, workflow := range data.Workflows {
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

func TestPublicBoundary(t *testing.T) {
	client := &http.Client{Timeout: 5*time.Second}
	for _, path := range []string{"/", "/api/v1/dags", "/a2a/agents/other/.well-known/agent-card.json"} {
		resp, err := client.Get("http://127.0.0.1:8080"+path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("public path %s returned %d, want 404", path, resp.StatusCode)
		}
	}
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

func assertUnbranded(t *testing.T, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "dagu") {
		t.Fatal("public response exposes engine branding")
	}
}
