package chat

import "github.com/you/ai-cli/internal/shared"

func (m Model) View() string {
	// TODO: Add word wrapping
	return shared.ChatStyle.Render(m.viewport.View() + "\n" + m.textarea.View())
}
