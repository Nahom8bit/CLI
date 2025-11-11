package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/you/ai-cli/internal/chat"
	"github.com/you/ai-cli/internal/cmd"
	"github.com/you/ai-cli/internal/logger"
)

func main() {
	flags := cmd.ParseFlags()

	log := logger.New(flags.Debug)

	initialModel := chat.New(log)

	p := tea.NewProgram(initialModel)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
