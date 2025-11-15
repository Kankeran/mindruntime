package viewscheduler

import (
	"mindruntime/internal/common"
	"mindruntime/internal/models/startpage"

	tea "github.com/charmbracelet/bubbletea"
)

type view struct {
	prev    *view
	current tea.Model
}

type Model struct {
	view view
}

func New() Model {
	return Model{
		view: view{
			prev:    nil,
			current: startpage.New(),
		},
	}
}

func (m Model) Init() tea.Cmd {
	return m.view.current.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case common.BackMsg:
		if m.view.prev == nil {
			return m, tea.Quit
		}
		m.view = *m.view.prev
	case common.ChangeModelMsg:
		prev := m.view
		m.view = view{
			prev:    &prev,
			current: msg.Model,
		}
	}

	var cmd tea.Cmd
	m.view.current, cmd = m.view.current.Update(msg)

	return m, cmd
}

func (m Model) View() string {
	return m.view.current.View()
}
