package terminal

import (
	"strconv"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rs/zerolog"
)

func TestTerminal_StartPty(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)
	defer m.cancel() // Ensure context is cancelled

	// Start a simple command
	cmd := m.StartPty()
	if cmd == nil {
		t.Fatal("expected a command, got nil")
	}

	// Simulate a tea program update cycle to process the command
	updatedModel, _ := m.Update(cmd())
	m = updatedModel.(Model)

	// Send some input to the pty
	_, err := m.Input([]byte("echo hello from pty\n"))
	if err != nil {
		t.Fatalf("failed to write to pty: %v", err)
	}

	// Kill the command
	if m.cmd != nil && m.cmd.Process != nil {
		m.cmd.Process.Kill()
	}

	// Wait for command to exit
	select {
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for command to exit")
	case <-m.ctx.Done():
		// Command exited
	}
}

func TestTerminal_ClearScreen(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	m.viewport.SetContent("some content\nmore content")
	m.Update(nil) // Trigger update to reflect content change
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	m.Update(nil) // Trigger update to reflect clear screen

	if m.viewport.View() != "" {
		t.Errorf("expected viewport to be empty, got '%s'", m.viewport.View())
	}
}

func TestTerminal_Scroll(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	// Fill viewport with content
	content := ""
	for i := 0; i < 100; i++ {
		content += "line " + strconv.Itoa(i) + "\n"
	}
	m.viewport.SetContent(content)
	m.viewport.Height = 10 // Set a small height for easy scrolling
	m.Update(nil) // Trigger update to reflect content change

	// Scroll down half a view
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	m.Update(nil) // Trigger update to reflect scroll
	if m.viewport.YOffset != 5 { // Half of 10 lines
		t.Errorf("expected YOffset to be 5, got %d", m.viewport.YOffset)
	}

	// Scroll up half a view
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m.Update(nil) // Trigger update to reflect scroll
	if m.viewport.YOffset != 0 {
		t.Errorf("expected YOffset to be 0, got %d", m.viewport.YOffset)
	}
}
