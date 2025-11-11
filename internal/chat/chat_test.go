package chat

import (
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rs/zerolog"
	"github.com/you/ai-cli/internal/shared"
)

func TestChat_SendPrompt(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)
	m.client = NewOllamaClient()

	var mu sync.Mutex
	var updatedModel tea.Model = m

	// Simulate sending a prompt
	m.textarea.SetValue("hello")
	updatedModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updatedModel.(Model)
	if cmd == nil {
		t.Fatal("expected a command, got nil")
	}

	// Simulate receiving a response
	responseChan := make(chan struct{})
	go func() {
		time.Sleep(1 * time.Second)
		mu.Lock()
		defer mu.Unlock()
		updatedModel, _ = m.Update(shared.ExecDoneMsg{})
		m = updatedModel.(Model)
		close(responseChan)
	}()

	// Wait for the response
	select {
	case <-responseChan:
		// Check for the response
		mu.Lock()
		defer mu.Unlock()
		if len(m.messages) == 0 {
			t.Fatal("expected a message, got none")
		}
	case <-time.After(6 * time.Second):
		t.Fatal("timed out waiting for response")
	}
}

func TestChat_RunCommand(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	// Simulate running a command
	m.textarea.SetValue("/run echo hi")
	msg, ok := ParseCommand(m.textarea.Value())
	if !ok {
		t.Fatal("expected a command, got nil")
	}

	runMsg, ok := msg.(shared.RunCommandMsg)
	if !ok {
		t.Fatalf("expected a RunCommandMsg, got %T", msg)
	}

	if runMsg.Command != "echo hi" {
		t.Errorf("expected command to be 'echo hi', got '%s'", runMsg.Command)
	}
}
