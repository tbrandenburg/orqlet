package main

import (
	"context"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, username, password string
		wantError                bool
	}{
		{name: "configured", username: "admin", password: "literal $password # value"},
		{name: "username only", username: "admin", wantError: true},
		{name: "password only", password: "test-password", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := initialCredentials(tc.username, tc.password)
			if tc.wantError {
				if err == nil || got != (credentials{}) {
					t.Fatal("partial credentials accepted")
				}
				if tc.password != "" && strings.Contains(err.Error(), tc.password) {
					t.Fatal("configuration error leaks password")
				}
				return
			}
			if err != nil || got.Username != tc.username || got.Password != tc.password || got.APIKey != "" {
				t.Fatal("configured credentials were not preserved")
			}
		})
	}
	first, err := initialCredentials("", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := initialCredentials("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []credentials{first, second} {
		b, err := hex.DecodeString(c.Password)
		if err != nil || len(b) != 32 || c.Username != "orqlet-admin" || c.APIKey != "" {
			t.Fatal("invalid generated administrator credentials")
		}
	}
	if first.Password == second.Password {
		t.Fatal("generated passwords must be independent")
	}
}

// Compose config is local and does not require starting a container or contacting the daemon.
func TestResolveSpawnCredentialsCompose(t *testing.T) {
	if err := exec.Command("docker", "compose", "version").Run(); err != nil {
		t.Skip("Docker Compose unavailable")
	}
	dir := t.TempDir()
	compose, err := os.ReadFile(filepath.Join("..", "..", "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), compose, 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, name := range []string{"ORQLET_ADMIN_USERNAME", "ORQLET_ADMIN_PASSWORD", "COMPOSE_ENV_FILES", "COMPOSE_DISABLE_ENV_FILE"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	writeEnv := func(value string) {
		t.Helper()
		if err := os.WriteFile(".env", []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"compose", "-f", "compose.yaml", "-p", "orqlet-credential-test"}
	env := []string{"ORQLET_BIND=127.0.0.1", "ORQLET_PORT=8081", "ORQLET_URL=http://127.0.0.1:8081"}
	resolve := func() (credentials, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return resolveSpawnCredentials(ctx, args, env)
	}
	writeEnv("ORQLET_ADMIN_USERNAME=local-admin\nORQLET_ADMIN_PASSWORD='literal $value # test'\n")
	got, err := resolve()
	if err != nil || got.Username != "local-admin" || got.Password != "literal $value # test" {
		t.Fatalf("Compose .env credentials were not preserved: error=%v, username matches=%t, password length=%d (want %d)", err, got.Username == "local-admin", len(got.Password), len("literal $value # test"))
	}
	t.Setenv("ORQLET_ADMIN_USERNAME", "shell-admin")
	t.Setenv("ORQLET_ADMIN_PASSWORD", "shell\x24\x24password\x24literal=with spaces")
	got, err = resolve()
	if err != nil || got.Username != "shell-admin" || got.Password != "shell\x24\x24password\x24literal=with spaces" {
		t.Fatalf("shell environment did not override .env: error=%v, username matches=%t, password length=%d (want %d)", err, got.Username == "shell-admin", len(got.Password), len("shell\x24\x24password\x24literal=with spaces"))
	}
	for _, name := range []string{"ORQLET_ADMIN_USERNAME", "ORQLET_ADMIN_PASSWORD"} {
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	writeEnv("ORQLET_ADMIN_USERNAME=local-admin\n")
	if got, err := resolve(); err == nil || got != (credentials{}) {
		t.Fatal("partial Compose credentials accepted")
	}
	writeEnv("ORQLET_ADMIN_USERNAME=\nORQLET_ADMIN_PASSWORD=\n")
	got, err = resolve()
	if err != nil || got.Username != "orqlet-admin" || len(got.Password) != 64 {
		t.Fatal("empty Compose credentials did not generate a password")
	}
}

func TestCheckPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := checkPort("127.0.0.1", port); err == nil {
		t.Fatal("busy port reported as available")
	}
	l.Close()
	if err := checkPort("127.0.0.1", port); err != nil {
		t.Fatalf("free port reported as unavailable: %v", err)
	}
}

func TestDockerErrorText(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""},
		{"only", "only"},
		{"Volume x Creating\nError: y\n", "Error: y"},
		{"Error: address already in use\nexit status 1", "Error: address already in use"},
		{"error: old\nERROR: new\nexit status 1", "ERROR: new"},
		{"port is already allocated\nexit status 1\n", "port is already allocated\nexit status 1"},
	} {
		if got := dockerErrorText(tc.input); got != tc.want {
			t.Errorf("dockerErrorText(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func assertFits(t *testing.T, m model, width, height int) string {
	t.Helper()
	view := m.View()
	assertWidth(t, view, width)
	if lines := strings.Count(view, "\n") + 1; lines > height {
		t.Fatalf("%dx%d: %d lines", width, height, lines)
	}
	return view
}

func TestSpawnFeedback(t *testing.T) {
	spawning := instance{Name: "orqlet-builder", Port: 8081}
	for _, size := range [][2]int{{40, 20}, {80, 24}, {120, 40}} {
		w, h := size[0], size[1]
		m := viewModel()
		m.rows = []instance{{Name: "orqlet", Port: 8080}}
		next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		m = next.(model)
		m.spawn, m.busy, m.status = spawnView{inst: spawning}, true, "Spawning orqlet-builder…"
		if view := assertFits(t, m, w, h); !strings.Contains(view, "orqlet-builder") || !strings.Contains(view, "starting") && w >= 80 {
			t.Fatalf("%dx%d: starting instance not shown:\n%s", w, h, view)
		}

		failure := errors.New("port 8081 is not available")
		next, _ = m.Update(event{refresh: true, rows: m.rows, selected: spawning,
			err: failure, spawned: true, spawnErr: failure})
		m = next.(model)
		if view := assertFits(t, m, w, h); !strings.Contains(view, "✗") || !strings.Contains(view, "failed") && w >= 80 {
			t.Fatalf("%dx%d: failure not shown:\n%s", w, h, view)
		}

		// A refresh dismisses the failure; so does a successful spawn.
		next, _ = m.Update(event{refresh: true, rows: m.rows})
		if view := assertFits(t, next.(model), w, h); strings.Contains(view, "✗") {
			t.Fatal("refresh did not dismiss the failed instance")
		}
		next, _ = m.Update(event{refresh: true, rows: append(m.rows, spawning), selected: spawning, spawned: true})
		view := assertFits(t, next.(model), w, h)
		if strings.Contains(view, "✗") || strings.Contains(view, "starting") {
			t.Fatal("successful spawn left a pending row")
		}
	}
}

func TestSpawnSuccessWithListError(t *testing.T) {
	m := viewModel()
	m.spawn = spawnView{inst: instance{Name: "orqlet-x", Port: 8082}}
	next, _ := m.Update(event{refresh: true, spawned: true, err: errors.New("docker ps failed")})
	if next.(model).spawn.failed {
		t.Fatal("a listing error was reported as a failed spawn")
	}
}

func TestParseSpawn(t *testing.T) {
	for in, want := range map[string]instance{
		"8081":         {Name: "orqlet-8081", Port: 8081},
		"builder 8082": {Name: "orqlet-builder", Port: 8082},
	} {
		got, err := parseSpawn(in)
		if err != nil || got != want {
			t.Errorf("parseSpawn(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "builder", "Builder 8081", "builder 80", "builder 70000", "a b 8081", "builder x"} {
		if _, err := parseSpawn(in); err == nil {
			t.Errorf("parseSpawn(%q) accepted invalid input", in)
		}
	}
}

func TestSpawnPromptStaysOpenOnBadInput(t *testing.T) {
	m := viewModel()
	m.mode = "spawn"
	m.input.SetValue("oops 99")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	if m.mode != "spawn" || m.input.Value() != "oops 99" || cmd != nil || m.busy || m.spawn.inst.Name != "" {
		t.Fatalf("bad input closed the prompt or started a spawn: mode=%q busy=%v", m.mode, m.busy)
	}
	if !strings.HasPrefix(m.status, "Error:") || !strings.Contains(m.View(), "port must be") {
		t.Fatalf("no visible error: %q", m.status)
	}
	m.input.SetValue("8081")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	if m.mode != "" || !m.busy || cmd == nil || m.spawn.inst != (instance{Name: "orqlet-8081", Port: 8081}) {
		t.Fatalf("valid input did not start a spawn: mode=%q busy=%v spawn=%+v", m.mode, m.busy, m.spawn)
	}
	if view := m.View(); !strings.Contains(view, "orqlet-8081") || !strings.Contains(view, "starting") {
		t.Fatalf("starting row missing:\n%s", view)
	}
}

func TestSpawnBlocksSecondSpawnWhileBusy(t *testing.T) {
	m := viewModel()
	m.rows = []instance{{Name: "orqlet", Port: 8080}}
	press := func(k string) (model, tea.Cmd) {
		next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		return next.(model), cmd
	}
	m, _ = press("n")
	if m.mode != "spawn" {
		t.Fatal("spawn prompt did not open")
	}
	m.input.SetValue("8081")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	// Do not run the asynchronous command: simulate an in-flight spawn.
	if !m.busy || m.mode != "" || cmd == nil || m.spawn.inst.Port != 8081 {
		t.Fatal("spawn did not enter the busy state")
	}
	pending := m.spawn
	for _, k := range []string{"n", "n", "i", "k", "r"} {
		m, cmd = press(k)
		if cmd != nil || m.mode != "" || !m.busy || m.spawn != pending {
			t.Fatalf("%q changed an in-flight spawn", k)
		}
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(model)
	if cmd != nil || m.spawn != pending || !m.busy {
		t.Fatal("enter changed an in-flight spawn")
	}
	next, _ = m.Update(event{refresh: true, rows: append(m.rows, pending.inst),
		selected: pending.inst, spawned: true})
	m = next.(model)
	m, _ = press("n")
	if m.busy || m.mode != "spawn" {
		t.Fatal("spawn prompt did not reopen after completion")
	}
}

func TestProtocolKeys(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if err := writeProtocolKeys(dir); err != nil {
		t.Fatal(err)
	}
	if err := writeProtocolKeys(dir); err == nil {
		t.Fatal("reused existing secret directory")
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("secret directory is not private")
	}
	seen := map[string]bool{}
	for _, name := range []string{"a2a_key", "mcp_key"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		key := string(b)
		raw, err := hex.DecodeString(strings.TrimPrefix(key, "dagu_"))
		if !strings.HasPrefix(key, "dagu_") || err != nil || len(raw) != 32 || seen[key] {
			t.Fatal("invalid or duplicate key")
		}
		seen[key] = true
	}
}
