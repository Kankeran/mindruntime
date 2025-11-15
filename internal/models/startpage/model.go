package startpage

import (
	"fmt"

	"mindruntime/internal/common"
	"mindruntime/internal/models/actionview"
	"mindruntime/internal/style"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	showActionOption = "Co teraz robić?"
	showTestOption   = "test akcji"
)

type option struct {
	text     string
	callback func() tea.Cmd
}

type Model struct {
	options        []option
	selectedOption int
}

func New() Model {
	m := Model{
		selectedOption: 0,
	}
	m.options = []option{
		{showActionOption, showAction},
		{showTestOption, showTest},
	}
	return m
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
		case "up":
			m.selectedOption = (m.selectedOption + len(m.options) - 1) % len(m.options)
		case "down":
			m.selectedOption = (m.selectedOption + 1) % len(m.options)
		case "enter":
			return m, m.options[m.selectedOption].callback()
		}
	}

	return m, nil
}

func (m Model) View() string {
	s := style.HotPink().Render("Wybierz opcję")
	s += "\n"
	for i, option := range m.options {
		s += style.HotPink().Render(fmt.Sprintf("\n%s%s", prefix(i == m.selectedOption), option.text))
	}
	s += style.Help().Render("\n\nctrl+c|Esc|Backspace to exit")
	return s
}

func prefix(selected bool) string {
	if selected {
		return "> "
	}
	return "  "
}

func showAction() tea.Cmd {
	return common.ChangeModel(actionview.New("Poczytaj książkę"))
}

func showTest() tea.Cmd {
	return common.ChangeModel(actionview.New("test"))
}
