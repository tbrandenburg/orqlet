package main

import (
	"fmt"
	"strings"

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

// Keep the selected instance visible even when the terminal is short.
func (m model) rowRange() (int, int) {
	count := min(len(m.rows), max(1, m.height/4))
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
	start, end := m.rowRange()
	// Three frames, two panel headings, up to two status lines, footer.
	reserved := 10 + max(1, end-start) + lipgloss.Height(footer(m.mode, width))
	if m.mode != "" {
		reserved += 4 // prompt heading, input and border
	}
	m.output.Height = max(1, m.height-reserved)
	m.output.SetYOffset(m.output.YOffset)
}

func (m model) View() string {
	width := max(1, m.width)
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
	return fit(lipgloss.JoinVertical(lipgloss.Left, sections...), width)
}
