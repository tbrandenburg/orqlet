package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
	"github.com/a2aproject/a2a-go/v2/a2aclient/agentcard"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"gopkg.in/yaml.v3"
)

const stateDir = ".orqlet-tui"

var validName = regexp.MustCompile("^[a-z0-9][a-z0-9_-]*$")

type config struct {
	Compose []string `yaml:"compose"`
	Bind    string   `yaml:"bind"`
}

type instance struct {
	Name string
	Port int
}

func (i instance) url() string {
	return fmt.Sprintf("http://127.0.0.1:%d", i.Port)
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	APIKey   string `json:"apiKey"`
}

func credentialPath(name string) string {
	return filepath.Join(stateDir, name+".json")
}

func readCredentials(name string) (credentials, error) {
	var c credentials
	if !validName.MatchString(name) {
		return c, errors.New("invalid Compose project name")
	}
	b, err := os.ReadFile(credentialPath(name))
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(b, &c)
	return c, err
}

func docker(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("docker %s: %w: %s", args[0], err, dockerErrorText(stderr.String()))
	}
	return out, nil
}

// Prefer the last explicit Docker error over trailing progress or exit status.
// Keep the full diagnostic when no line is marked as an error.
func dockerErrorText(s string) string {
	s = strings.TrimSpace(s)
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.Contains(strings.ToLower(line), "error") {
			return line
		}
	}
	return s
}

func checkPort(bind string, port int) error {
	l, err := net.Listen("tcp", net.JoinHostPort(bind, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("port %d is not available", port)
	}
	return l.Close()
}

func list(ctx context.Context) ([]instance, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := docker(ctx, nil, "ps", "--filter", "label=com.docker.compose.service=orqlet", "--format", "{{.ID}}")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(out))
	if len(ids) == 0 {
		return nil, nil
	}
	out, err = docker(ctx, nil, append([]string{"inspect"}, ids...)...)
	if err != nil {
		return nil, err
	}
	var containers []struct {
		Config struct {
			Labels map[string]string
		}
		NetworkSettings struct {
			Ports map[string][]struct {
				HostIP   string
				HostPort string
			}
		}
	}
	if err := json.Unmarshal(out, &containers); err != nil {
		return nil, err
	}
	var rows []instance
	for _, c := range containers {
		name := c.Config.Labels["com.docker.compose.project"]
		if !validName.MatchString(name) {
			continue
		}
		for _, p := range c.NetworkSettings.Ports["8080/tcp"] {
			port, err := strconv.Atoi(p.HostPort)
			if err == nil && port > 0 && port <= 65535 && (p.HostIP == "127.0.0.1" || p.HostIP == "0.0.0.0") {
				rows = append(rows, instance{Name: name, Port: port})
				break
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Name == rows[j].Name {
			return rows[i].Port < rows[j].Port
		}
		return rows[i].Name < rows[j].Name
	})
	return rows, nil
}

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func post(ctx context.Context, url, token string, payload any, field string) (string, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("%s: %s", url, res.Status)
	}
	var data map[string]any
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&data); err != nil {
		return "", err
	}
	value, _ := data[field].(string)
	if value == "" {
		return "", fmt.Errorf("missing %s in API response", field)
	}
	return value, nil
}

func waitReady(ctx context.Context, base string) error {
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/", nil)
		if err != nil {
			return err
		}
		res, err := httpClient.Do(req)
		if err == nil {
			res.Body.Close()
			if res.StatusCode >= 200 && res.StatusCode < 400 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// Resolve the effective service environment using Compose itself, so .env,
// interpolation and shell-environment precedence match a normal deployment.
func resolveSpawnCredentials(ctx context.Context, args, env []string) (credentials, error) {
	out, err := docker(ctx, env, append(append([]string(nil), args...), "config", "--format", "json")...)
	if err != nil {
		// Compose diagnostics may contain interpolated secret values.
		return credentials{}, errors.New("cannot resolve Compose configuration for administrator credentials; check Compose files and environment")
	}
	var resolved struct {
		Services map[string]struct {
			Environment map[string]string `json:"environment"`
		} `json:"services"`
	}
	if err := json.Unmarshal(out, &resolved); err != nil {
		return credentials{}, errors.New("cannot decode resolved Compose configuration")
	}
	service, ok := resolved.Services["orqlet"]
	if !ok {
		return credentials{}, errors.New("Compose configuration has no orqlet service")
	}
	// Compose config escapes literal dollars in rendered JSON so the output
	// can be reused as a Compose file. Undo exactly that serialization layer.
	return initialCredentials(
		strings.ReplaceAll(service.Environment["DAGU_AUTH_BUILTIN_INITIAL_ADMIN_USERNAME"], "\x24\x24", "\x24"),
		strings.ReplaceAll(service.Environment["DAGU_AUTH_BUILTIN_INITIAL_ADMIN_PASSWORD"], "\x24\x24", "\x24"),
	)
}

func initialCredentials(username, password string) (credentials, error) {
	if (username == "") != (password == "") {
		return credentials{}, errors.New("set both ORQLET_ADMIN_USERNAME and ORQLET_ADMIN_PASSWORD or leave both empty")
	}
	if username != "" {
		return credentials{Username: username, Password: password}, nil
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return credentials{}, err
	}
	return credentials{Username: "orqlet-admin", Password: hex.EncodeToString(secret[:])}, nil
}

func spawn(ctx context.Context, cfg config, i instance) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	// Fail before creating anything that would have to be cleaned up.
	if err := checkPort(cfg.Bind, i.Port); err != nil {
		return err
	}
	// Never bootstrap over an existing project or its persistent data.
	for _, args := range [][]string{
		{"ps", "-a", "--filter", "label=com.docker.compose.project=" + i.Name, "--format", "{{.ID}}"},
		{"volume", "ls", "--filter", "label=com.docker.compose.project=" + i.Name, "--format", "{{.Name}}"},
	} {
		out, err := docker(ctx, nil, args...)
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(out)) != "" {
			return errors.New("Compose project already exists; choose a different name")
		}
	}
	args := []string{"compose"}
	for _, file := range cfg.Compose {
		args = append(args, "-f", file)
	}
	args = append(args, "-p", i.Name)
	env := []string{
		"ORQLET_BIND=" + cfg.Bind,
		"ORQLET_PORT=" + strconv.Itoa(i.Port),
		"ORQLET_URL=" + i.url(),
	}
	c, err := resolveSpawnCredentials(ctx, args, env)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return err
	}
	// Save recovery credentials before launch, without overwriting an existing file.
	path := credentialPath(i.Name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("recovery credentials %s already exist; choose a different name", path)
	}
	if err != nil {
		return err
	}
	err = json.NewEncoder(f).Encode(c)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}

	args = append(args, "up", "--build", "-d")
	env = append(env,
		"ORQLET_ADMIN_USERNAME="+c.Username,
		"ORQLET_ADMIN_PASSWORD="+c.Password,
	)
	if _, err := docker(ctx, env, args...); err != nil {
		return err
	}
	ready, stop := context.WithTimeout(ctx, 90*time.Second)
	defer stop()
	if err := waitReady(ready, i.url()); err != nil {
		return err
	}
	// Native management API, used only to provision the scoped A2A key.
	token, err := post(ready, i.url()+"/api/v1/auth/login", "", map[string]string{
		"username": c.Username, "password": c.Password,
	}, "token")
	if err != nil {
		return err
	}
	c.APIKey, err = post(ready, i.url()+"/api/v1/api-keys", token, map[string]any{
		"name": "tui", "role": "operator", "allowedSurfaces": []string{"a2a"},
		"attributionClass": "service_account", "serviceAccountName": "tui",
	}, "key")
	if err != nil {
		return err
	}
	// Replace atomically; preserve the initial credentials if writing fails.
	tmp, err := os.CreateTemp(stateDir, ".credentials-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(c)
	closeErr = tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func send(ctx context.Context, i instance, key, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if key == "" {
		c, err := readCredentials(i.Name)
		if err == nil {
			key = c.APIKey
		}
	}
	if key == "" {
		return "", errors.New("no A2A key; press k to enter a scoped key")
	}
	endpoint := i.url() + "/a2a/agents/orqlet"
	auth := "Bearer " + key
	card, err := agentcard.DefaultResolver.Resolve(ctx, endpoint+"/.well-known/agent-card.json",
		agentcard.WithRequestHeader("Authorization", auth))
	if err != nil {
		return "", err
	}
	// Only send credentials to the selected local instance.
	if card == nil || len(card.SupportedInterfaces) != 1 || card.SupportedInterfaces[0] == nil {
		return "", errors.New("unexpected Agent Card interfaces")
	}
	iface := card.SupportedInterfaces[0]
	if iface.URL != endpoint || iface.ProtocolVersion != "1.0" || iface.ProtocolBinding != a2a.TransportProtocolJSONRPC {
		return "", errors.New("unexpected Agent Card endpoint or protocol")
	}
	client := a2aclient.NewJSONRPCTransport(iface.URL, nil)
	defer client.Destroy()
	headers := a2aclient.ServiceParams{
		"Authorization":    {auth},
		a2a.SvcParamVersion: {"1.0"},
	}
	result, err := client.SendMessage(ctx, headers, &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(prompt)),
		Config:  &a2a.SendMessageConfig{ReturnImmediately: true},
	})
	if err != nil {
		return "", err
	}
	task, ok := result.(*a2a.Task)
	if !ok {
		return pretty(result), nil
	}
	if task == nil || task.ID == "" {
		return "", errors.New("missing A2A task ID")
	}
	id := task.ID
	for !task.Status.State.Terminal() {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("task %s: %w (remote task may still run)", id, ctx.Err())
		case <-time.After(time.Second):
		}
		task, err = client.GetTask(ctx, headers, &a2a.GetTaskRequest{ID: id})
		if err != nil {
			return "", fmt.Errorf("task %s: %w", id, err)
		}
		if task == nil || task.ID != id {
			return "", errors.New("unexpected task response")
		}
	}
	var parts []string
	for _, artifact := range task.Artifacts {
		if artifact == nil {
			continue
		}
		for _, part := range artifact.Parts {
			if part != nil {
				parts = append(parts, pretty(part.Data()))
			}
		}
	}
	if len(parts) == 0 {
		parts = append(parts, pretty(task))
	}
	return fmt.Sprintf("Task %s: %s\n%s", id, task.Status.State, strings.Join(parts, "\n")), nil
}

func pretty(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// spawnView is the instance being started, or the last one that failed.
type spawnView struct {
	inst    instance
	started time.Time
	failed  bool
	err     string
}

// parseSpawn reads "8081" or "builder 8081"; a lone port also names the instance.
func parseSpawn(value string) (instance, error) {
	fields := strings.Fields(value)
	if len(fields) == 1 {
		fields = append(fields, fields[0])
	}
	if len(fields) != 2 || !validName.MatchString(fields[0]) {
		return instance{}, errors.New("enter a port (8081) or a name and port (builder 8081)")
	}
	port, err := strconv.Atoi(fields[1])
	if err != nil || port < 1024 || port > 65535 {
		return instance{}, errors.New("port must be 1024–65535")
	}
	return instance{Name: "orqlet-" + fields[0], Port: port}, nil
}

type event struct {
	rows     []instance
	refresh  bool
	selected instance
	status   string
	response string
	err      error
	spawned  bool
	spawnErr error
}

type model struct {
	ctx       context.Context
	cfg       config
	rows      []instance
	cursor    int
	keys      map[instance]string
	input     textinput.Model
	output    viewport.Model
	mode      string
	status    string
	busy      bool
	spawn     spawnView
	width     int
	height    int
	spin      spinner.Model
}

func (m model) Init() tea.Cmd {
	if m.busy {
		return tea.Batch(m.refresh(), m.spin.Tick)
	}
	return m.refresh()
}

// A fresh spinner ID prevents a queued tick from a previous operation
// from restarting its animation.
func (m *model) beginBusy(status string, cmd tea.Cmd) tea.Cmd {
	m.busy, m.status = true, status
	m.spin = newSpinner()
	return tea.Batch(cmd, m.spin.Tick)
}

func (m model) refresh() tea.Cmd {
	return func() tea.Msg {
		rows, err := list(m.ctx)
		return event{rows: rows, refresh: true, err: err, status: "Ready"}
	}
}

func (m model) selected() (instance, bool) {
	if m.cursor >= 0 && m.cursor < len(m.rows) {
		return m.rows[m.cursor], true
	}
	return instance{}, false
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if !m.busy {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
		m.resize()
		return m, nil
	case event:
		old, _ := m.selected()
		if msg.selected.Name != "" {
			old = msg.selected
		}
		if msg.refresh {
			m.rows = msg.rows
			m.cursor = 0
			for n, i := range m.rows {
				if i == old {
					m.cursor = n
					break
				}
			}
		}
		switch {
		case msg.spawned && msg.spawnErr != nil:
			m.spawn.failed, m.spawn.err = true, msg.spawnErr.Error()
		case msg.spawned, msg.refresh:
			m.spawn = spawnView{}
		}
		m.busy = false
		m.status = msg.status
		if msg.err != nil {
			m.status = "Error: " + msg.err.Error()
		}
		if msg.response != "" {
			m.output.SetContent(safe(msg.response))
			m.output.GotoTop()
		}
		m.resize()
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// Pause keyboard actions while the normal UI cannot fit. A resize
		// restores the same selection, prompt and response.
		if m.tooShort() {
			if m.mode == "" && msg.String() == "q" {
				return m, tea.Quit
			}
			return m, nil
		}
		if m.mode != "" {
			switch msg.String() {
			case "esc":
				m.mode = ""
				m.input.Blur()
				m.input.Reset()
				m.resize()
				return m, nil
			case "enter":
				value := strings.TrimSpace(m.input.Value())
				var target instance
				if m.mode == "spawn" && value != "" {
					var err error
					if target, err = parseSpawn(value); err != nil {
						// Keep the prompt open so the input can be corrected.
						m.status = "Error: " + err.Error()
						return m, nil
					}
				}
				mode := m.mode
				m.mode = ""
				m.input.Blur()
				m.input.Reset()
				m.resize()
				if value == "" {
					return m, nil
				}
				if mode == "spawn" {
					i := target
					m.spawn = spawnView{inst: i, started: time.Now()}
					cmd := m.beginBusy("Spawning "+i.Name+"…", func() tea.Msg {
						spawnErr := spawn(m.ctx, m.cfg, i)
						rows, err := list(m.ctx)
						if spawnErr != nil {
							err = spawnErr
						}
						return event{rows: rows, refresh: true, selected: i, status: "Spawned " + i.Name,
							err: err, spawned: true, spawnErr: spawnErr}
					})
					return m, cmd
				}
				i, ok := m.selected()
				if !ok {
					return m, nil
				}
				if mode == "key" {
					m.keys[i] = value
					m.status = "A2A key set for this session"
					return m, nil
				}
				key := m.keys[i]
				m.output.SetContent(safe(i.Name + "\nYou: " + value))
				m.output.GotoTop()
				cmd := m.beginBusy("Waiting for "+i.Name+"…", func() tea.Msg {
					response, err := send(m.ctx, i, key, value)
					if err != nil {
						return event{err: err}
					}
					return event{status: "Response received", response: i.Name + "\nYou: " + value + "\n\n" + response}
				})
				return m, cmd
			}
		} else {
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "pgup", "pgdown":
				m.resize()
				var cmd tea.Cmd
				m.output, cmd = m.output.Update(msg)
				return m, cmd
			}
			if m.busy {
				return m, nil
			}
			switch msg.String() {
			case "up":
				m.cursor = max(0, m.cursor-1)
			case "down":
				if m.cursor+1 < len(m.rows) {
					m.cursor++
				}
			case "r":
				cmd := m.beginBusy("Refreshing…", m.refresh())
				return m, cmd
			case "n", "i", "k":
				m.input.Reset()
				m.input.EchoMode = textinput.EchoNormal
				if msg.String() == "n" {
					m.mode = "spawn"
					m.input.Prompt = "Name and port: "
					m.input.Placeholder = "8081  or  builder 8081"
				} else if _, ok := m.selected(); ok {
					m.mode = "message"
					m.input.Prompt = "Message: "
					m.input.Placeholder = "Hello Orqlet"
					if msg.String() == "k" {
						m.mode = "key"
						m.input.Prompt = "A2A key: "
						m.input.Placeholder = ""
						m.input.EchoMode = textinput.EchoPassword
					}
				} else {
					return m, nil
				}
				m.resize()
				cmd := m.input.Focus()
				return m, cmd
			}
			return m, nil
		}
	}
	if m.mode != "" {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func main() {
	b, err := os.ReadFile("orqlet-tui.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var cfg config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(cfg.Compose) == 0 || cfg.Bind != "127.0.0.1" {
		fmt.Fprintln(os.Stderr, "configure Compose files and bind: 127.0.0.1")
		os.Exit(1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := model{
		ctx: ctx, cfg: cfg, keys: make(map[instance]string),
		input: textinput.New(), output: viewport.New(78, 8),
		busy: true, status: "Discovering…", width: 80, height: 24,
		spin: newSpinner(),
	}
	m.resize()
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
