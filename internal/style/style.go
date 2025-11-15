package style

import "github.com/charmbracelet/lipgloss"

var (
	hotPinkStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#464646"))
)

func HotPink() lipgloss.Style {
	return hotPinkStyle
}

func Help() lipgloss.Style {
	return helpStyle
}
