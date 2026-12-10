package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
)

var (
	accent = lipgloss.AdaptiveColor{Light: "54", Dark: "141"}
	grey   = lipgloss.AdaptiveColor{Light: "243", Dark: "245"}
	green  = lipgloss.AdaptiveColor{Light: "28", Dark: "78"}
	red    = lipgloss.AdaptiveColor{Light: "124", Dark: "203"}

	title     = lipgloss.NewStyle().Foreground(accent).Bold(true)
	muted     = lipgloss.NewStyle().Foreground(grey)
	box       = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(grey).Padding(0, 1)
	boxActive = box.BorderForeground(accent)
	selected  = lipgloss.NewStyle().Foreground(accent).Bold(true)
	dot       = lipgloss.NewStyle().Foreground(green)
	errText   = lipgloss.NewStyle().Foreground(red)
	key       = lipgloss.NewStyle().Foreground(accent).Bold(true)
)

func newSpinner() spinner.Model {
	return spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(key))
}

func fit(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(max(1, width)).Render(s)
}

func framed(style lipgloss.Style, body string, width int) string {
	if width < 5 {
		return fit(body, width)
	}
	// Width includes padding but not the border. Clip the content before
	// adding the frame so long text cannot push the right border out.
	return style.Width(width - 2).Render(fit(body, width-4))
}

func panel(heading, body string, width int) string {
	return framed(box, title.Render(heading)+"\n"+body, width)
}

func statusLine(m model, width int) string {
	status := safe(m.status)
	switch {
	case strings.HasPrefix(status, "Error:"):
		// Give errors two lines rather than hiding all of a long diagnostic.
		return fit(errText.Width(width).MaxHeight(2).Render(status), width)
	case m.busy:
		return fit(m.spin.View()+muted.Render(status), width)
	default:
		return fit(muted.Render(status), width)
	}
}

func footer(mode string, width int) string {
	pairs := [][2]string{
		{"↑↓", "select"}, {"n", "spawn"}, {"r", "refresh"}, {"i", "message"},
		{"k", "key"}, {"PgUp/PgDn", "response"}, {"q", "quit"},
	}
	if mode != "" {
		pairs = [][2]string{{"Enter", "confirm"}, {"Esc", "back"}}
	}
	var lines []string
	line := ""
	for _, pair := range pairs {
		item := fit(key.Render(pair[0])+" "+muted.Render(pair[1]), width)
		if line != "" && lipgloss.Width(line+"  "+item) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += "  "
		}
		line += item
	}
	return strings.Join(append(lines, line), "\n")
}

// Reserve room for the three frames, two panel headings, status and footer.
func (m model) fixedRows() int {
	width := max(1, m.width)
	rows := 9 + lipgloss.Height(statusLine(m, width)) + lipgloss.Height(footer(m.mode, width))
	if m.mode != "" {
		rows += 4 // prompt heading, input and border
	}
	return rows
}

// Allow one instance row and one response row, including when a prompt
// opens or the status grows to two lines.
func (m model) minimumHeight() int {
	width := max(1, m.width)
	normal := 11 + lipgloss.Height(footer("", width))
	prompt := 15 + lipgloss.Height(footer("message", width))
	return max(normal, prompt) + 2 + m.pendingLines()
}

func (m model) pendingLines() int {
	if m.spawn.inst.Name == "" {
		return 0
	}
	return 1
}

func (m model) instanceLines() int {
	start, end := m.rowRange()
	return max(1, end-start+m.pendingLines())
}

// Show an instance that is starting, or the last one that failed to start,
// below the running ones.
func (m model) spawnLine(width int) string {
	s := m.spawn
	if s.inst.Name == "" {
		return ""
	}
	head := safe(s.inst.Name) + "  " + fmt.Sprintf("127.0.0.1:%d", s.inst.Port)
	if s.failed {
		return fit(errText.Render("  ✗ "+head+"  failed: "+safe(s.err)), width)
	}
	elapsed := time.Since(s.started).Round(time.Second)
	return fit("  "+m.spin.View()+" "+muted.Render(fmt.Sprintf("%s  starting… %s", head, elapsed)), width)
}

func (m model) tooShort() bool {
	return m.height < m.minimumHeight()
}

// Keep the selected instance visible without consuming the response area.
func (m model) rowRange() (int, int) {
	count := min(len(m.rows), max(1, min(m.height/4, m.height-m.fixedRows()-1-m.pendingLines())))
	start := max(0, m.cursor-count+1)
	return start, min(len(m.rows), start+count)
}

func (m *model) resize() {
	width := max(1, m.width)
	inner := width
	if width >= 5 {
		inner = width - 4
	}
	m.output.Width = inner
	m.input.Width = max(1, inner-1) // leave room for the input cursor
	reserved := m.fixedRows() + m.instanceLines()
	m.output.Height = max(1, m.height-reserved)
	m.output.SetYOffset(m.output.YOffset)
}

func (m model) View() string {
	width := max(1, m.width)
	if m.tooShort() {
		notice := title.Render("ORQLET") + "\n" +
			muted.Render(fmt.Sprintf("Terminal too short. Resize to at least %d rows.", m.minimumHeight())) + "\n" +
			statusLine(m, width) + "\n" + muted.Render("Ctrl+C quit")
		return lipgloss.NewStyle().MaxHeight(max(1, m.height)).Render(fit(notice, width))
	}
	m.resize()
	inner := m.output.Width
	header := framed(box, title.Render("ORQLET")+"  "+muted.Render(fmt.Sprintf("%d instances · local", len(m.rows))), width)
	var rows []string
	start, end := m.rowRange()
	for n := start; n < end; n++ {
		i := m.rows[n]
		cursor, rowStyle := "  ", lipgloss.NewStyle()
		if n == m.cursor {
			cursor, rowStyle = "▸ ", selected
		}
		addr := fmt.Sprintf("127.0.0.1:%d", i.Port)
		name := safe(i.Name)
		// Preserve the address on normal terminals, even for long names.
		nameWidth := inner - lipgloss.Width(cursor+"● "+"  "+addr)
		if nameWidth > 0 {
			name = fit(name, nameWidth)
		}
		rows = append(rows, fit(rowStyle.Render(cursor)+dot.Render("●")+" "+rowStyle.Render(name+"  "+addr), inner))
	}
	if line := m.spawnLine(inner); line != "" {
		rows = append(rows, line)
	}
	if len(rows) == 0 {
		rows = append(rows, muted.Render("No instances. Press n to spawn one."))
	}
	sections := []string{
		header,
		panel("Instances", strings.Join(rows, "\n"), width),
		panel("A2A response", m.output.View(), width),
		statusLine(m, width),
	}
	if m.mode != "" {
		input := m.input
		heading := strings.TrimSpace(input.Prompt)
		input.Prompt = ""
		sections = append(sections, framed(boxActive, title.Render(heading)+"\n"+input.View(), width))
	}
	sections = append(sections, footer(m.mode, width))
	return lipgloss.NewStyle().MaxHeight(max(1, m.height)).Render(fit(lipgloss.JoinVertical(lipgloss.Left, sections...), width))
}
