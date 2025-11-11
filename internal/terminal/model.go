package terminal

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/creack/pty"
	"github.com/rs/zerolog"
)

// Model is the tea.Model for the terminal pane.
type Model struct {
	viewport viewport.Model
	pty      *os.File
	cmd      *exec.Cmd
	// output   chan []byte // No longer needed
	ptySize  chan ptySizeMsg // Channel for pty resize messages
	logger   zerolog.Logger

	ctx    context.Context
	cancel context.CancelFunc
}

// New creates a new terminal model.
func New(logger zerolog.Logger) Model {
	vp := viewport.New(100, 20) // Initial size, will be updated
	ctx, cancel := context.WithCancel(context.Background())

	return Model{
		viewport: vp,
		// output:   make(chan []byte), // No longer needed
		ptySize:  make(chan ptySizeMsg),
		logger:   logger,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Init initializes the terminal model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update updates the terminal model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height
		m.ptySize <- ptySizeMsg(msg)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+u":
			m.viewport.HalfViewUp()
		case "ctrl+d":
			m.viewport.HalfViewDown()
		case "ctrl+l":
			m.viewport.SetContent("")
			m.viewport.GotoTop()
		}
	case []byte: // New output from the pty
		m.viewport.SetContent(m.viewport.View() + string(msg))
		m.viewport.GotoBottom()
	}

	return m, cmd
}

// View renders the terminal model.
func (m Model) View() string {
	return m.viewport.View()
}

// StartPty starts a new pseudo-terminal and runs the user's shell.
func (m *Model) StartPty() tea.Cmd {
	return func() tea.Msg {
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "bash" // Fallback
		}

		c := exec.CommandContext(m.ctx, shell, "-l")
		c.Env = append(os.Environ(), "TERM=xterm-256color")

		var err error
		m.pty, err = pty.Start(c)
		if err != nil {
			return err
		}
		m.cmd = c

		// Handle pty resize
		go func() {
			for {
				select {
				case <-m.ctx.Done(): // Use the context for cancellation
					return
				case size := <-m.ptySize:
					pty.Setsize(m.pty, &pty.Winsize{Rows: uint16(size.Height), Cols: uint16(size.Width)})
				}
			}
		}()

		// Read output from the pty line by line and send it as messages
		return func() tea.Msg {
			scanner := bufio.NewScanner(m.pty)
			for scanner.Scan() {
				line := scanner.Bytes()
				if len(line) > 0 {
					// Send each line as a message to the tea program
					// This will be handled by the Update method
					return line
				}
			}
			if err := scanner.Err(); err != nil {
				m.logger.Error().Err(err).Msg("error reading from pty")
			}
			return nil // No more output
		}
	}
}

// ptySizeMsg is a message to resize the pty.
type ptySizeMsg tea.WindowSizeMsg

// Write implements io.Writer, for writing to the viewport.
// This method is no longer used for sending output to the viewport,
// but it's kept for potential future use or if other parts of the code
// still expect it.
func (m *Model) Write(p []byte) (n int, err error) {
	// m.output <- p // No longer needed
	return len(p), nil
}

// Input writes a byte slice to the PTY's stdin.
func (m *Model) Input(b []byte) (int, error) {
	if m.pty == nil {
		return 0, io.ErrClosedPipe
	}
	return m.pty.Write(b)
}
