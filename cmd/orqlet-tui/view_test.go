package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func viewModel() model {
	return model{
		ctx: context.Background(), keys: make(map[instance]string),
		input: textinput.New(), output: viewport.New(76, 8),
		width: 80, height: 30, spin: newSpinner(), status: "Ready",
	}
}

func assertWidth(t *testing.T, view string, width int) {
	t.Helper()
	for _, line := range strings.Split(view, "\n") {
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("width %d: rendered line is %d cells: %q", width, got, line)
		}
	}
}

func TestViewWidths(t *testing.T) {
	for _, width := range []int{1, 4, 20, 39, 40, 80, 120} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m := viewModel()
			m.rows = []instance{{Name: strings.Repeat("a", 100), Port: 8080}, {Name: "orqlet-builder", Port: 8081}}
			m.output.SetContent(safe("You: Hello\n\x1b[31m"+strings.Repeat("界", 100)+"\x1b[0m\nTask: completed"))
			m.status = "Error: " + strings.Repeat("long diagnostic ", 40)
			next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
			m = next.(model)
			assertWidth(t, m.View(), width)
			m.rows = nil
			assertWidth(t, m.View(), width)
			m.busy, m.status = true, "Waiting for orqlet…"
			assertWidth(t, m.View(), width)
			m.busy = false
			m.mode = "message"
			m.input.Prompt = "Message: "
			m.input.SetValue(strings.Repeat("界", 100))
			assertWidth(t, m.View(), width)
		})
	}
}

func TestViewContent(t *testing.T) {
	m := viewModel()
	m.rows = []instance{{Name: "orqlet", Port: 8080}}
	m.output.SetContent(safe("You: Hello\n\x1b]52;clipboard\x07\nTask: completed"))
	view := m.View()
	for _, want := range []string{"ORQLET", "1 instances", "Instances", "▸", "●", "127.0.0.1:8080", "A2A response", "Task: completed", "Ready", "spawn", "quit", "╭", "╯"} {
		if !strings.Contains(view, want) {
			t.Errorf("missing %q in view", want)
		}
	}
	if strings.Contains(view, "\x1b]52;") || strings.ContainsRune(view, '\x07') {
		t.Fatal("untrusted response contains a terminal control sequence")
	}
	m.rows = nil
	if !strings.Contains(m.View(), "No instances. Press n to spawn one.") {
		t.Fatal("missing empty state")
	}
	m.status = "Error: " + strings.Repeat("diagnostic ", 100)
	if !strings.Contains(m.View(), "Error:") {
		t.Fatal("missing error state")
	}
}

func TestSpinnerLifecycle(t *testing.T) {
	m := viewModel()
	m.busy = true
	tick := m.spin.Tick()
	next, cmd := m.Update(tick)
	m = next.(model)
	if cmd == nil {
		t.Fatal("busy spinner did not schedule a tick")
	}
	next, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 24})
	m = next.(model)
	if !m.busy || m.output.Width != 36 {
		t.Fatal("busy resize lost state or viewport width")
	}
	assertWidth(t, m.View(), 40)
	next, _ = m.Update(event{status: "Ready"})
	m = next.(model)
	if m.busy {
		t.Fatal("completion did not clear busy")
	}
	if _, cmd := m.Update(tick); cmd != nil {
		t.Fatal("idle spinner scheduled a tick")
	}
	m.beginBusy("Refreshing…", nil)
	if _, cmd := m.Update(tick); cmd != nil {
		t.Fatal("old spinner tick restarted after a new operation")
	}
	if _, cmd := m.Update(m.spin.Tick()); cmd == nil {
		t.Fatal("new operation did not start its spinner")
	}
}

func TestPromptModes(t *testing.T) {
	m := viewModel()
	m.rows = []instance{{Name: "orqlet", Port: 8080}}
	for _, tc := range []struct{ key, mode string }{{"n", "spawn"}, {"k", "key"}, {"i", "message"}} {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)})
		m = next.(model)
		if m.mode != tc.mode {
			t.Fatalf("%s: expected %s, got %s", tc.key, tc.mode, m.mode)
		}
		assertWidth(t, m.View(), m.width)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(model)
		if m.mode != "" {
			t.Fatal("escape did not close prompt")
		}
	}
}
