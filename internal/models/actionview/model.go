package actionview

import (
	"mindruntime/internal/common"
	"mindruntime/internal/style"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	action string
}

func New(action string) Model {
	return Model{action: action}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "backspace":
			return m, common.Back
		}
	}

	return m, nil
}

func (m Model) View() string {
	s := style.HotPink().Render(m.action)
	s += style.Help().Render("\n\nctrl+c|Esc|Backspace to exit")
	return s
}
