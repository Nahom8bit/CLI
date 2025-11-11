package shared

// RunCommandMsg is a message to run a command in the terminal.
type RunCommandMsg struct {
	Command string
}

// SaveFileMsg is a message to save the content of the editor to a file.
type SaveFileMsg struct {
	Content string
	Path    string
}

// ExecDoneMsg is a message to indicate that a command has finished executing.
type ExecDoneMsg struct {
	Err error
}

// PickFileMsg is a message to open the file picker.
type PickFileMsg struct{}

// ConfigReloadMsg is a message to reload the configuration.
type ConfigReloadMsg struct{}
