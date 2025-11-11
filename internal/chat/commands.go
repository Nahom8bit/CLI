package chat

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/you/ai-cli/internal/shared"
)

// ParseCommand parses a slash command from the input string.
func ParseCommand(input string) (tea.Msg, bool) {
	if !strings.HasPrefix(input, "/") {
		return nil, false
	}

	parts := strings.SplitN(input, " ", 2)
	command := parts[0]
	args := ""
	if len(parts) > 1 {
		args = parts[1]
	}

	switch command {
	case "/run":
		return shared.RunCommandMsg{Command: args}, true
	case "/code":
		// TODO: Implement /code command
		return nil, true
	case "/test":
		// TODO: Implement /test command
		return nil, true
	case "/commit":
		// TODO: Implement /commit command
		return nil, true
	}

	return nil, false
}
