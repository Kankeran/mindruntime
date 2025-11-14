package main

import (
	"fmt"
	"os"

	"mindruntime/internal/models"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	p := tea.NewProgram(models.StartPage{}, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("An error occur: %v", err)
		os.Exit(1)
	}
}
