package ui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/maazghani/podtui/internal/podman"
)

type Options struct {
	Version   string
	Podman    string
	DemoOnly  bool
	AltScreen bool
}

type mode int

const (
	modeNormal mode = iota
	modeHelp
)

type Model struct {
	version     string
	client      podman.Client
	demoOnly    bool
	width       int
	height      int
	selected    int
	filter      textinput.Model
	mode        mode
	snapshot    podman.Snapshot
	loading     bool
	message     string
	messageKind string
	lastUpdated time.Time
}

type snapshotMsg struct {
	snapshot podman.Snapshot
	err      error
}

type refreshTickMsg time.Time

func New(opts Options) Model {
	filter := textinput.New()
	filter.Placeholder = "Filter running containers..."
	filter.Prompt = ""
	filter.CharLimit = 120

	version := opts.Version
	if version == "" {
		version = "dev"
	}
	snapshot := podman.DemoSnapshot()
	if opts.DemoOnly {
		snapshot.Demo = true
	}
	return Model{
		version:     version,
		client:      podman.NewClient(opts.Podman),
		demoOnly:    opts.DemoOnly,
		filter:      filter,
		snapshot:    snapshot,
		message:     "Connected to local",
		messageKind: "ok",
		lastUpdated: time.Now(),
	}
}

func (m Model) Init() tea.Cmd {
	if m.demoOnly {
		return nil
	}
	m.loading = true
	return tea.Batch(loadSnapshot(m.client), refreshTick())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case snapshotMsg:
		m.loading = false
		m.snapshot = msg.snapshot
		m.lastUpdated = time.Now()
		if msg.err != nil {
			m.message = "Podman unavailable; showing demo data"
			m.messageKind = "warn"
		} else if len(msg.snapshot.Warnings) > 0 {
			m.message = msg.snapshot.Warnings[0]
			m.messageKind = "warn"
		} else {
			m.message = "Connected to local"
			m.messageKind = "ok"
		}
		m.clampSelection()
		return m, nil

	case refreshTickMsg:
		if m.demoOnly {
			return m, refreshTick()
		}
		if m.loading {
			return m, refreshTick()
		}
		m.loading = true
		return m, tea.Batch(loadSnapshot(m.client), refreshTick())
	}

	if key, ok := msg.(tea.KeyMsg); ok {
		if m.mode == modeHelp {
			switch key.String() {
			case "esc", "q", "?", "f1":
				m.mode = modeNormal
				return m, nil
			case "ctrl+c":
				return m, tea.Quit
			}
		}
		if m.filter.Focused() {
			switch key.String() {
			case "esc", "enter":
				m.filter.Blur()
				return m, nil
			case "ctrl+c":
				return m, tea.Quit
			}
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.clampSelection()
			return m, cmd
		}

		switch key.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "f1", "?":
			m.mode = modeHelp
			return m, nil
		case "/":
			m.filter.Focus()
			return m, nil
		case "r":
			if m.demoOnly {
				m.message = "demo data refreshed"
				m.messageKind = "ok"
				return m, nil
			}
			m.loading = true
			return m, loadSnapshot(m.client)
		case "up", "k":
			m.moveSelection(-1)
		case "down", "j":
			m.moveSelection(1)
		case "home", "g":
			m.selected = 0
		case "end", "G":
			m.selected = len(m.visibleContainers()) - 1
			m.clampSelection()
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	width := max(72, m.width)
	height := max(20, m.height)
	top := m.renderTop(width)
	bodyHeight := max(10, height-lipgloss.Height(top)-1)
	body := m.renderBody(width, bodyHeight)
	content := lipgloss.JoinVertical(lipgloss.Left, top, body)
	return screenStyle.Width(width).Height(height).Render(content)
}

func loadSnapshot(client podman.Client) tea.Cmd {
	return func() tea.Msg {
		snapshot, err := client.Load(context.Background())
		return snapshotMsg{snapshot: snapshot, err: err}
	}
}

func refreshTick() tea.Cmd {
	return tea.Tick(8*time.Second, func(t time.Time) tea.Msg {
		return refreshTickMsg(t)
	})
}

func (m *Model) moveSelection(delta int) {
	count := len(m.visibleContainers())
	if count == 0 {
		m.selected = 0
		return
	}
	next := m.selected + delta
	if next < 0 {
		next = count - 1
	}
	if next >= count {
		next = 0
	}
	m.selected = next
}

func (m *Model) clampSelection() {
	count := len(m.visibleContainers())
	if count == 0 {
		m.selected = 0
		return
	}
	if m.selected >= count {
		m.selected = count - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m Model) selectedContainer() (podman.Container, bool) {
	containers := m.visibleContainers()
	if len(containers) == 0 {
		return podman.Container{}, false
	}
	index := clamp(m.selected, 0, len(containers)-1)
	return containers[index], true
}

func (m Model) visibleContainers() []podman.Container {
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	containers := make([]podman.Container, 0, len(m.snapshot.Containers))
	for _, container := range m.snapshot.Containers {
		if !container.IsRunning() {
			continue
		}
		if query == "" {
			containers = append(containers, container)
			continue
		}
		haystack := strings.ToLower(strings.Join([]string{
			container.Name,
			container.ID,
			container.Image,
			container.State,
			container.Status,
			container.Ports,
			container.DisplayCommand(),
			strings.Join(container.EnvKeys, " "),
			strings.Join(container.UsageClues(), " "),
		}, " "))
		if strings.Contains(haystack, query) {
			containers = append(containers, container)
		}
	}
	return containers
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func fit(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text + strings.Repeat(" ", width-lipgloss.Width(text))
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width(string(runes)+"…") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func cell(text string, width int, style lipgloss.Style) string {
	rendered := style.Render(fit(text, width))
	if pad := width - lipgloss.Width(rendered); pad > 0 {
		rendered += strings.Repeat(" ", pad)
	}
	return rendered
}

func scrollStart(selected, window, count int) int {
	if count <= window {
		return 0
	}
	half := window / 2
	start := selected - half
	if start < 0 {
		return 0
	}
	if start+window > count {
		return count - window
	}
	return start
}

func compactTime(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	if len(s) <= 22 {
		return s
	}
	return s[:19]
}
