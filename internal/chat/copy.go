package chat

import "github.com/atotto/clipboard"

// CopyLastAnswer copies the last answer to the clipboard.
func (m *Model) CopyLastAnswer() error {
	if len(m.messages) == 0 {
		return nil // No messages to copy
	}
	// Assuming the last message is the answer
	lastMessage := m.messages[len(m.messages)-1]
	return clipboard.WriteAll(lastMessage)
}
