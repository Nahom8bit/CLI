package editor

import (
	"os"
)

// Save writes the content of the editor to the file at the current path.
func (m *Model) Save() error {
	if m.path == "" {
		return os.ErrNotExist // No file path set
	}

	content := m.textarea.Value()
	if len(content) > 0 && content[len(content)-1] != '\n' {
		content += "\n"
	}

	err := os.WriteFile(m.path, []byte(content), 0644)
	if err != nil {
		return err
	}

	m.dirty = false
	m.logger.Info().Str("path", m.path).Msg("file saved")
	return nil
}
