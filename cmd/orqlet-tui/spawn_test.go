package main

import (
	"errors"
	"net"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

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
