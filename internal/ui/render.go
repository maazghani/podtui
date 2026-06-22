package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/maazghani/podtui/internal/podman"
)

func (m Model) renderTop(width int) string {
	innerWidth := max(1, width-4)
	statusDot := green
	statusText := "Connected to local"
	if m.messageKind == "err" {
		statusDot = red
		statusText = "Needs attention"
	} else if m.messageKind == "warn" || m.snapshot.Demo {
		statusDot = yellow
		statusText = "Demo"
	}
	if m.loading {
		statusText = "Refreshing"
	}

	left := lipgloss.JoinHorizontal(lipgloss.Center,
		lipgloss.NewStyle().Bold(true).Foreground(mauve).Background(surface0).Padding(0, 1).Render("⬡"),
		" ",
		brandStyle.Render("podtui"),
		" ",
		mutedStyle.Render("running containers"),
		"  ",
		mutedStyle.Render("v"+m.version),
	)
	right := lipgloss.JoinHorizontal(lipgloss.Center,
		lipgloss.NewStyle().Foreground(statusDot).Render("●"),
		" ",
		subtitleStyle.Render(statusText),
	)
	gap := innerWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	row := left + strings.Repeat(" ", gap) + right
	return lipgloss.NewStyle().
		Padding(1, 2, 0, 2).
		Background(crust).
		Render(row)
}

func (m Model) renderBody(width, height int) string {
	leftWidth := clamp(width*34/100, 34, 52)
	rightWidth := max(30, width-leftWidth-3)
	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.renderList(leftWidth, height),
		lipgloss.NewStyle().Width(1).Render(""),
		m.renderDetails(rightWidth, height),
	)
	if m.mode == modeHelp {
		return lipgloss.JoinVertical(lipgloss.Left, body, m.renderHelp(width-4))
	}
	return body
}

func (m Model) renderList(width, height int) string {
	contentWidth := max(12, width-6)
	contentHeight := max(6, height-4)
	containers := m.visibleContainers()
	filter := m.filter
	filter.Width = max(8, contentWidth-12)
	query := filter.View()
	if strings.TrimSpace(query) == "" && !filter.Focused() {
		query = mutedStyle.Render("⌕  filter running containers")
	} else {
		query = "⌕  " + query
	}
	search := searchStyle.Width(max(8, contentWidth-8)).Render(query)
	if filter.Focused() {
		search = searchFocusedStyle.Width(max(8, contentWidth-8)).Render(query)
	}

	header := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Running"),
		subtitleStyle.Render(fmt.Sprintf("%d containers", len(containers))),
		search,
	)

	listHeight := max(1, contentHeight-lipgloss.Height(header)-2)
	lines := make([]string, 0, listHeight)
	if len(containers) == 0 {
		lines = append(lines, mutedStyle.Render("No running containers found."))
	} else {
		selected := clamp(m.selected, 0, len(containers)-1)
		start := scrollStart(selected, listHeight/3, len(containers))
		maxRows := max(1, listHeight/3)
		end := min(len(containers), start+maxRows)
		for index := start; index < end; index++ {
			row := containerRow(containers[index], contentWidth)
			if index == selected {
				row = rowSelectedStyle.Width(contentWidth).Render(row)
			}
			lines = append(lines, row)
		}
	}
	keys := mutedStyle.Render(fit("j/k move  / filter  r refresh  ?  q", contentWidth))
	content := clipLines(lipgloss.JoinVertical(lipgloss.Left, header, strings.Join(lines, "\n"), keys), contentHeight)
	return panelHotStyle.Copy().
		Width(contentWidth).
		Height(contentHeight).
		Padding(1, 2).
		Render(content)
}

func containerRow(container podman.Container, width int) string {
	nameW := max(12, width*42/100)
	stateW := max(10, width-nameW-1)
	cpu := container.Stats.CPU
	if cpu == "" && container.Stats.CPUPercent > 0 {
		cpu = fmt.Sprintf("%.1f%%", container.Stats.CPUPercent)
	}
	if cpu == "" {
		cpu = "-"
	}
	line1 := lipgloss.JoinHorizontal(lipgloss.Top,
		cell("⬡ "+container.Name, nameW, lipgloss.NewStyle().Foreground(text).Bold(true)),
		cell(cpu, stateW, lipgloss.NewStyle().Foreground(green)),
	)
	line2 := cell(container.Image, width, lipgloss.NewStyle().Foreground(blue))
	line3 := cell(container.SummaryLine(), width, subtitleStyle)
	return line1 + "\n" + line2 + "\n" + line3
}

func (m Model) renderDetails(width, height int) string {
	contentWidth := max(20, width-6)
	contentHeight := max(6, height-4)
	container, ok := m.selectedContainer()
	if !ok {
		return panelStyle.Copy().
			Width(contentWidth).
			Height(contentHeight).
			Padding(1, 2).
			Render(m.renderEmpty(contentWidth, contentHeight, "No running containers", "Start an MCP server container and refresh."))
	}

	blocks := []string{
		m.renderDetailHeader(container, contentWidth),
		detailSection("Usage clues", container.UsageClues(), contentWidth),
		detailSection("Command", []string{container.DisplayCommand()}, contentWidth),
		detailSection("Ports", splitList(container.Ports), contentWidth),
		detailSection("Networks", networkLines(container), contentWidth),
		detailSection("Mounts", mountLines(container), contentWidth),
		detailSection("Resources", resourceLines(container), contentWidth),
		detailSection("Env keys", envLines(container), contentWidth),
		detailSection("Labels", labelLines(container), contentWidth),
	}
	content := clipLines(strings.Join(compactBlocks(blocks), "\n\n"), contentHeight)
	return panelStyle.Copy().
		Width(contentWidth).
		Height(contentHeight).
		Padding(1, 2).
		Render(content)
}

func (m Model) renderDetailHeader(container podman.Container, width int) string {
	main, detail := container.StatusLabel()
	status := lipgloss.NewStyle().Foreground(green).Render("● " + main)
	meta := []string{
		"ID " + container.ShortID(12),
		"PID " + valueOrDash(fmt.Sprintf("%d", container.PID), container.PID == 0),
		compactTime(detail),
	}
	if container.WorkingDir != "" {
		meta = append(meta, "wd "+container.WorkingDir)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Copy().Bold(true).Render(fit(container.Name, width)),
		lipgloss.NewStyle().Foreground(blue).Render(fit(container.Image, width)),
		status+"  "+subtitleStyle.Render(fit(strings.Join(meta, "  "), max(1, width-lipgloss.Width(status)-2))),
	)
}

func detailSection(title string, lines []string, width int) string {
	lines = cleanLines(lines)
	if len(lines) == 0 {
		return ""
	}
	rendered := []string{headerCellStyle.Render(title)}
	for _, line := range lines {
		rendered = append(rendered, subtitleStyle.Render("  "+fit(line, max(1, width-2))))
	}
	return strings.Join(rendered, "\n")
}

func networkLines(container podman.Container) []string {
	if len(container.Networks) == 0 {
		return []string{"-"}
	}
	lines := make([]string, 0, len(container.Networks))
	for _, network := range container.Networks {
		parts := []string{network.Name}
		if network.IP != "" {
			parts = append(parts, network.IP)
		}
		if len(network.Aliases) > 0 {
			parts = append(parts, "aliases "+strings.Join(network.Aliases, ", "))
		}
		lines = append(lines, strings.Join(parts, "  "))
	}
	return lines
}

func mountLines(container podman.Container) []string {
	if len(container.Mounts) == 0 {
		return []string{"-"}
	}
	lines := make([]string, 0, min(len(container.Mounts), 8))
	for _, mount := range container.Mounts {
		access := "ro"
		if mount.RW {
			access = "rw"
		}
		source := mount.Source
		if source == "" {
			source = mount.Name
		}
		lines = append(lines, fmt.Sprintf("%s -> %s (%s %s)", source, mount.Destination, mount.Type, access))
		if len(lines) == 8 {
			break
		}
	}
	return lines
}

func resourceLines(container podman.Container) []string {
	stats := container.Stats
	lines := []string{}
	if stats.CPU != "" {
		lines = append(lines, "CPU "+stats.CPU)
	} else if stats.CPUPercent > 0 {
		lines = append(lines, fmt.Sprintf("CPU %.1f%%", stats.CPUPercent))
	}
	for _, item := range []string{
		prefixed("Memory", stats.MemUsage),
		prefixed("Mem %", stats.MemPercent),
		prefixed("Net I/O", stats.NetIO),
		prefixed("Block I/O", stats.BlockIO),
		prefixed("PIDs", stats.PIDs),
	} {
		if item != "" {
			lines = append(lines, item)
		}
	}
	if len(lines) == 0 {
		return []string{"-"}
	}
	return lines
}

func envLines(container podman.Container) []string {
	if len(container.EnvKeys) == 0 {
		return []string{"-"}
	}
	lines := append([]string(nil), container.EnvKeys...)
	if len(lines) > 12 {
		lines = append(lines[:12], fmt.Sprintf("+%d more", len(container.EnvKeys)-12))
	}
	return lines
}

func labelLines(container podman.Container) []string {
	if len(container.Labels) == 0 {
		return []string{"-"}
	}
	keys := make([]string, 0, len(container.Labels))
	for key := range container.Labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, min(len(keys), 10))
	for _, key := range keys {
		value := container.Labels[key]
		if strings.Contains(strings.ToLower(key+" "+value), "mcp") ||
			strings.Contains(key, "compose") ||
			strings.Contains(key, "podman") ||
			len(lines) < 4 {
			lines = append(lines, key+"="+value)
		}
		if len(lines) == 10 {
			break
		}
	}
	return lines
}

func (m Model) renderHelp(width int) string {
	rows := []string{
		"? / F1  help",
		"j / k   move selection",
		"/       filter running containers",
		"r       refresh from podman",
		"q       quit",
		"",
		"Only running containers are shown. Env values stay hidden; only env keys are displayed.",
	}
	return modalStyle.Width(width).Render(titleStyle.Render("Keys") + "\n" + subtitleStyle.Render(strings.Join(rows, "\n")))
}

func (m Model) renderEmpty(width, height int, title, subtitle string) string {
	box := lipgloss.NewStyle().
		Width(max(20, width-4)).
		Height(max(3, min(6, height-1))).
		Align(lipgloss.Center, lipgloss.Center).
		Foreground(subtext0).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(surface0).
		Render(titleStyle.Render(title) + "\n" + subtitleStyle.Render(subtitle))
	return lipgloss.Place(width, max(4, height), lipgloss.Center, lipgloss.Center, box)
}

func compactBlocks(blocks []string) []string {
	out := blocks[:0]
	for _, block := range blocks {
		if strings.TrimSpace(block) != "" {
			out = append(out, block)
		}
	}
	return out
}

func cleanLines(lines []string) []string {
	out := lines[:0]
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func splitList(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" {
		return []string{"-"}
	}
	parts := strings.Split(value, ",")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}

func prefixed(label, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return label + " " + value
}

func valueOrDash(value string, dash bool) string {
	if dash || strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func clipLines(value string, height int) string {
	if height <= 0 {
		return ""
	}
	lines := strings.Split(value, "\n")
	if len(lines) <= height {
		return value
	}
	clipped := append([]string(nil), lines[:height]...)
	if len(clipped) > 0 {
		clipped[len(clipped)-1] = mutedStyle.Render("…")
	}
	return strings.Join(clipped, "\n")
}
