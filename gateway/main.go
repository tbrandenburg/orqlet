package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	backend = "http://engine:8080"
	agent = "/a2a/agents/orqlet"
	card = agent + "/.well-known/agent-card.json"
)

// Set by the release build from the Git tag.
var version = "dev"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+card, a2a)
	mux.HandleFunc("POST "+agent, a2a)
	mux.HandleFunc("/mcp", serveMCP)
	log.Fatal((&http.Server{
		Addr: ":8080", Handler: mux,
		ReadHeaderTimeout: 5*time.Second,
	}).ListenAndServe())
}

// The public key is the same opaque credential with an Orqlet prefix.
// The engine still validates the key and its permitted protocol surface.
func upstreamKey(r *http.Request) (string, bool) {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	suffix, ok := strings.CutPrefix(token, "orqlet_")
	return "dagu_" + suffix, strings.EqualFold(scheme, "Bearer") && ok && suffix != ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="Orqlet"`)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

var upstreamHTTP = &http.Client{
	Timeout: 60*time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Only the published A2A agent is routed. Public metadata is translated;
// message parts and output artifacts are never rewritten.
func a2a(w http.ResponseWriter, r *http.Request) {
	key, ok := upstreamKey(r)
	if !ok {
		unauthorized(w)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, backend+r.URL.Path, http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("A2A-Version", r.Header.Get("A2A-Version"))
	resp, err := upstreamHTTP.Do(req)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Workflow service unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		unauthorized(w)
		return
	}
	if resp.StatusCode != http.StatusOK {
		http.Error(w, http.StatusText(resp.StatusCode), resp.StatusCode)
		return
	}

	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	var payload map[string]any
	if err := dec.Decode(&payload); err != nil {
		http.Error(w, "Invalid workflow service response", http.StatusBadGateway)
		return
	}
	if r.URL.Path == card {
		brandCard(payload)
	} else {
		brandTask(payload)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(payload)
}

func brandCard(c map[string]any) {
	if schemes, ok := c["securitySchemes"].(map[string]any); ok {
		if scheme, exists := schemes["dagu"]; exists {
			delete(schemes, "dagu")
			schemes["bearer"] = scheme
		}
	}
	if requirements, ok := c["securityRequirements"].([]any); ok {
		for _, entry := range requirements {
			if req, ok := entry.(map[string]any); ok {
				if scopes, exists := req["dagu"]; exists {
					delete(req, "dagu")
					req["bearer"] = scopes
				}
			}
		}
	}
	if caps, ok := c["capabilities"].(map[string]any); ok {
		// The engine-specific optional extension is not part of our public contract.
		delete(caps, "extensions")
	}
}

func brandTask(payload map[string]any) {
	if err, ok := payload["error"].(map[string]any); ok {
		if message, ok := err["message"].(string); ok {
			err["message"] = strings.ReplaceAll(strings.ReplaceAll(message, "Dagu", "Orqlet"), "dagu", "orqlet")
		}
	}
	task, _ := payload["result"].(map[string]any)
	if wrapped, ok := task["task"].(map[string]any); ok {
		task = wrapped
	}
	status, _ := task["status"].(map[string]any)
	message, _ := status["message"].(map[string]any)
	parts, _ := message["parts"].([]any)
	for _, entry := range parts {
		if part, ok := entry.(map[string]any); ok {
			switch part["text"] {
			case "The run failed. Operators can read the details in Dagu.":
				part["text"] = "The workflow failed. Contact an operator for details."
			case "The run waits for a person in Dagu.":
				part["text"] = "The workflow is waiting for an operator."
			}
		}
	}
}

type bearerTransport struct {
	key string
	denied atomic.Bool
}

func (b *bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.Header.Set("Authorization", "Bearer "+b.key)
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err == nil && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
		b.denied.Store(true)
	}
	return resp, err
}

type workflowList struct {
	Workflows []workflow `json:"workflows"`
}
type workflow struct {
	Name string `json:"name"`
	Suspended bool `json:"suspended"`
}

// The initial public MCP contract is intentionally read-only. Reuse the
// upstream MCP operation, but project only the fields we promise externally.
func serveMCP(w http.ResponseWriter, r *http.Request) {
	key, ok := upstreamKey(r)
	if !ok {
		unauthorized(w)
		return
	}
	transport := &bearerTransport{key: key}
	client := mcp.NewClient(&mcp.Implementation{Name: "orqlet", Version: version}, nil)
	session, err := client.Connect(r.Context(), &mcp.StreamableClientTransport{
		Endpoint: backend+"/mcp",
		HTTPClient: &http.Client{
			Transport: transport, Timeout: 10*time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		DisableStandaloneSSE: true,
		MaxRetries: -1,
	}, &mcp.ClientSessionOptions{ProtocolVersion: "2026-07-28"})
	if err != nil {
		if transport.denied.Load() {
			unauthorized(w)
		} else {
			http.Error(w, "Workflow service unavailable", http.StatusBadGateway)
		}
		return
	}
	defer session.Close()

	server := mcp.NewServer(&mcp.Implementation{Name: "orqlet", Title: "Orqlet", Version: version}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name: "list_workflows", Description: "List available workflows.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, workflowList, error) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "dagu_read", Arguments: map[string]any{"target": "dags"},
		})
		if err != nil || result == nil || result.IsError {
			return nil, workflowList{}, errors.New("Unable to list workflows")
		}
		var data struct {
			Data struct {
				Items []workflow `json:"items"`
			} `json:"data"`
		}
		raw, err := json.Marshal(result.StructuredContent)
		if err != nil || json.NewDecoder(bytes.NewReader(raw)).Decode(&data) != nil || data.Data.Items == nil {
			return nil, workflowList{}, errors.New("Invalid workflow list")
		}
		return nil, workflowList{Workflows: data.Data.Items}, nil
	})
	mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, PropagateRequestCancellation: true},
	).ServeHTTP(w, r)
}
