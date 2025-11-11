package chat

import (
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rs/zerolog"
	"github.com/you/ai-cli/internal/shared"
)

// Model is the tea.Model for the chat pane.
type Model struct {
	// client is the client for the AI service.
	client interface{} // TODO: replace with actual client
	viewport viewport.Model
	textarea textarea.Model
	messages []string
	err      error
	logger   zerolog.Logger
}

func New(logger zerolog.Logger) Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.Focus()

	vp := viewport.New(100, 20) // Initial size, will be updated

	return Model{
		textarea: ta,
		viewport: vp,
		logger:   logger,
	}
}

func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			prompt := m.textarea.Value()
			m.textarea.Reset()
			m.messages = append(m.messages, prompt)
			// TODO: Send prompt to client
			return m, func() tea.Msg {
				// Simulate a response
				time.Sleep(1 * time.Second)
				return shared.ExecDoneMsg{}
			}
		}
	case shared.ExecDoneMsg:
		m.messages = append(m.messages, "This is a response from Ollama.")
	}

	return m, tea.Batch(tiCmd, vpCmd)
}


