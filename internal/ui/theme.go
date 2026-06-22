package ui

import "github.com/charmbracelet/lipgloss"

const (
	crust    = lipgloss.Color("#11111b")
	mantle   = lipgloss.Color("#181825")
	base     = lipgloss.Color("#1e1e2e")
	surface0 = lipgloss.Color("#313244")
	surface1 = lipgloss.Color("#45475a")
	surface2 = lipgloss.Color("#585b70")
	overlay0 = lipgloss.Color("#6c7086")
	overlay1 = lipgloss.Color("#7f849c")
	overlay2 = lipgloss.Color("#9399b2")
	subtext0 = lipgloss.Color("#a6adc8")
	subtext1 = lipgloss.Color("#bac2de")
	text     = lipgloss.Color("#cdd6f4")
	lavender = lipgloss.Color("#b4befe")
	blue     = lipgloss.Color("#89b4fa")
	sapphire = lipgloss.Color("#74c7ec")
	teal     = lipgloss.Color("#94e2d5")
	green    = lipgloss.Color("#a6e3a1")
	yellow   = lipgloss.Color("#f9e2af")
	peach    = lipgloss.Color("#fab387")
	maroon   = lipgloss.Color("#eba0ac")
	red      = lipgloss.Color("#f38ba8")
	mauve    = lipgloss.Color("#cba6f7")
	pink     = lipgloss.Color("#f5c2e7")
)

var (
	screenStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(crust)

	panelStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(base).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(surface0)

	panelHotStyle = panelStyle.Copy().
			BorderForeground(surface1)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(text)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(subtext0)

	mutedStyle = lipgloss.NewStyle().
			Foreground(overlay2)

	faintStyle = lipgloss.NewStyle().
			Foreground(overlay0)

	brandStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(mauve)

	brandBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(mauve).
			Background(surface0).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(surface1).
			Padding(0, 1)

	searchStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(mantle).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(surface0).
			Padding(0, 1)

	searchFocusedStyle = searchStyle.Copy().
				BorderForeground(mauve)

	buttonStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(mantle).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(surface0).
			Padding(0, 2)

	buttonPrimaryStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(text).
				Background(mauve).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(mauve).
				Padding(0, 2)

	navSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(text).
				Background(surface0).
				Padding(0, 1)

	navStyle = lipgloss.NewStyle().
			Foreground(subtext1).
			Padding(0, 1)

	pillStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(surface0).
			Padding(0, 1)

	activePillStyle = pillStyle.Copy().
			Foreground(text).
			Background(mauve)

	headerCellStyle = lipgloss.NewStyle().
			Foreground(subtext0).
			Bold(true)

	rowSelectedStyle = lipgloss.NewStyle().
				Background(surface0)

	modalStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(mantle).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(mauve).
			Padding(1, 2)
)
