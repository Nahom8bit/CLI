package chat

import "github.com/charmbracelet/bubbles/key"

// KeyMap is the keymap for the chat pane.
type KeyMap struct {
	Send key.Binding
	Quit key.Binding
	Prev key.Binding
	Next key.Binding
	Copy key.Binding
}

// DefaultKeyMap is the default keymap for the chat pane.
var DefaultKeyMap = KeyMap{
	Send: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "send message"),
	),
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c", "esc"),
		key.WithHelp("ctrl+c/esc", "quit"),
	),
	Prev: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "previous message"),
	),
	Next: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "next message"),
	),
	Copy: key.NewBinding(
		key.WithKeys("ctrl+y"),
		key.WithHelp("ctrl+y", "copy last answer"),
	),
}
