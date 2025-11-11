package editor

import (
	"bytes"
	stdhtml "html" // Alias standard html package
	"strings"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rs/zerolog"
)

// Model is the tea.Model for the editor pane.
type Model struct {
	textarea    textarea.Model
	path        string
	dirty       bool
	syntaxLexer string // e.g., "go", "markdown", "json"
	logger      zerolog.Logger

	undoStack     []string
	undoStackPos  int
	maxUndoStack  int
}

// New creates a new editor model.
func New(logger zerolog.Logger) Model {
	ta := textarea.New()
	ta.Placeholder = "Start typing or open a file..."
	ta.ShowLineNumbers = true
	ta.Focus()

	return Model{
		textarea: ta,
		logger:   logger,

		undoStack:    []string{ta.Value()},
		undoStackPos: 0,
		maxUndoStack: 100,
	}
}

// Init initializes the editor model.
func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

// Update updates the editor model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)

	// Update dirty flag
	if m.textarea.Value() != m.undoStack[m.undoStackPos] {
		m.dirty = true
	} else {
		m.dirty = false
	}

	return m, cmd
}

// View renders the editor model.
func (m Model) View() string {
	if m.syntaxLexer == "" {
		return m.textarea.View()
	}

	lexer := lexers.Get(m.syntaxLexer)
	if lexer == nil {
		lexer = lexers.Fallback
	}

	style := styles.GitHub
	formatter := html.New(html.WithClasses(true))

	iterator, err := lexer.Tokenise(nil, m.textarea.Value())
	if err != nil {
		m.logger.Error().Err(err).Msg("failed to tokenize source")
		return m.textarea.View() // Fallback to plain text
	}

	var buf bytes.Buffer
	err = formatter.Format(&buf, style, iterator)
	if err != nil {
		m.logger.Error().Err(err).Msg("failed to format tokens")
		return m.textarea.View() // Fallback to plain text
	}

	// The output from formatter.Format is HTML. We need to convert it to plain text
	// and then apply lipgloss styling. This is a simplified approach.
	// A more robust solution would involve a custom Chroma formatter that directly
	// outputs lipgloss styles.
	highlightedHTML := buf.String()

	// Remove HTML tags and unescape entities for now.
	// This will lose the highlighting, but prevent HTML from being rendered directly.
	// A proper solution would involve parsing the HTML and applying lipgloss styles.
	plainText := stripHTMLTags(highlightedHTML)
	plainText = stdhtml.UnescapeString(plainText)

	// Apply a basic lipgloss style for now.
	// This will not be true syntax highlighting, but will prevent errors.
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#F8F8F2")).Render(plainText)
}

// stripHTMLTags removes HTML tags from a string.
func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// PushUndo adds the current textarea content to the undo stack.
func (m *Model) PushUndo() {
	// If we are not at the end of the stack, truncate it
	if m.undoStackPos < len(m.undoStack)-1 {
		m.undoStack = m.undoStack[:m.undoStackPos+1]
	}

	m.undoStack = append(m.undoStack, m.textarea.Value())
	if len(m.undoStack) > m.maxUndoStack {
		m.undoStack = m.undoStack[1:] // Remove the oldest entry
	} else {
		m.undoStackPos++
	}
}

// Undo reverts the textarea to the previous state in the undo stack.
func (m *Model) Undo() {
	if m.undoStackPos > 0 {
		m.undoStackPos--
		m.textarea.SetValue(m.undoStack[m.undoStackPos])
		m.dirty = true // Undo always makes it dirty
	}
}

// Redo advances the textarea to the next state in the undo stack.
func (m *Model) Redo() {
	if m.undoStackPos < len(m.undoStack)-1 {
		m.undoStackPos++
		m.textarea.SetValue(m.undoStack[m.undoStackPos])
		m.dirty = true // Redo always makes it dirty
	}
}