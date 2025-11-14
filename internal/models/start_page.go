package models

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	hotPink   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7"))
	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#464646"))
)

type StartPage struct{}

func (s StartPage) Init() tea.Cmd {
	return nil
}

func (s StartPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return s, tea.Quit
		}
	}

	return s, nil
}

func (s StartPage) View() string {
	return hotPink.Render("Hello") + helpStyle.Render("\n\nctrl+c to exit")
}
