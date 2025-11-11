package editor

import (
	"io/ioutil"
	"mime"
	"path/filepath"

	"github.com/alecthomas/chroma/v2/lexers"
)

// Open loads a file from the given path, detects its mime type, and sets the appropriate lexer.
func (m *Model) Open(path string) error {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}

	m.textarea.SetValue(string(content))
	m.path = path
	m.dirty = false

	// Detect mime type and set lexer
	mimeType := mime.TypeByExtension(filepath.Ext(path))
	if mimeType == "" {
		mimeType = "text/plain" // Default to plain text if no specific mime type is found
	}

	lexer := lexers.Match(path)
	if lexer == nil {
		// If no lexer found by path, try by mime type
		lexer = lexers.Match(mimeType)
	}
	if lexer != nil {
		m.syntaxLexer = lexer.Config().Name
	} else {
		m.syntaxLexer = "" // No specific lexer found
	}

	return nil
}
