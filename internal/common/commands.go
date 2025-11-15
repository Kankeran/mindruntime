package common

import tea "github.com/charmbracelet/bubbletea"

type BackMsg struct{}

func Back() tea.Msg {
	return BackMsg{}
}

type ChangeModelMsg struct {
	Model tea.Model
}

func ChangeModel(model tea.Model) tea.Cmd {
	return func() tea.Msg {
		return ChangeModelMsg{
			Model: model,
		}
	}
}
