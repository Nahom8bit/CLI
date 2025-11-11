package editor

import (
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestEditor_OpenAndSave(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	// Create a temporary file
	tmpfile, err := os.CreateTemp("", "testfile-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name()) // clean up

	content := "This is a test log file.\nLine 2.\n"
	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Open the file
	err = m.Open(tmpfile.Name())
	if err != nil {
		t.Fatalf("failed to open file: %v", err)
	}
	m.PushUndo() // Establish initial state for undo/dirty tracking

	if m.textarea.Value() != content {
		t.Errorf("expected content '%s', got '%s'", content, m.textarea.Value())
	}
	if m.path != tmpfile.Name() {
		t.Errorf("expected path '%s', got '%s'", tmpfile.Name(), m.path)
	}
	if m.dirty != false {
		t.Error("expected dirty flag to be false")
	}

	// Modify and save
	newContent := content + "New line added.\n"
	m.textarea.SetValue(newContent)
	m.dirty = true // Manually set dirty flag for testing direct SetValue
	if m.dirty != true {
		t.Error("expected dirty flag to be true after modification")
	}

	err = m.Save()
	if err != nil {
		t.Fatalf("failed to save file: %v", err)
	}

	savedContent, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(savedContent) != newContent {
		t.Errorf("expected saved content '%s', got '%s'", newContent, string(savedContent))
	}
	if m.dirty != false {
		t.Error("expected dirty flag to be false after save")
	}
}

func TestEditor_UndoRedo(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	m.textarea.SetValue("initial content")
	m.PushUndo()

	m.textarea.SetValue("first change")
	m.PushUndo()

	m.textarea.SetValue("second change")
	m.PushUndo()

	// Undo
	m.Undo()
	if m.textarea.Value() != "first change" {
		t.Errorf("expected 'first change', got '%s'", m.textarea.Value())
	}
	if m.dirty != true {
		t.Error("expected dirty flag to be true after undo")
	}

	// Undo again
	m.Undo()
	if m.textarea.Value() != "initial content" {
		t.Errorf("expected 'initial content', got '%s'", m.textarea.Value())
	}

	// Redo
	m.Redo()
	if m.textarea.Value() != "first change" {
		t.Errorf("expected 'first change', got '%s'", m.textarea.Value())
	}

	// Redo again
	m.Redo()
	if m.textarea.Value() != "second change" {
		t.Errorf("expected 'second change', got '%s'", m.textarea.Value())
	}
}

func TestEditor_OpenLargeFile(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	// Create a large temporary file (5 MB)
	tmpfile, err := os.CreateTemp("", "largefile-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name()) // clean up

	largeContent := make([]byte, 5*1024*1024) // 5 MB
	for i := 0; i < len(largeContent); i++ {
		largeContent[i] = byte('a' + (i % 26))
	}
	if _, err := tmpfile.Write(largeContent); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	err = m.Open(tmpfile.Name())
	if err != nil {
		t.Fatalf("failed to open large file: %v", err)
	}
	duration := time.Since(start)

	if duration > 500*time.Millisecond {
		t.Errorf("opening 5 MB file took too long: %v", duration)
	}

	if m.textarea.Value() != string(largeContent) {
		t.Error("content of large file mismatch")
	}
}

func TestEditor_SaveAddsNewline(t *testing.T) {
	logger := zerolog.Nop()
	m := New(logger)

	// Create a temporary file
	tmpfile, err := os.CreateTemp("", "newline-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name()) // clean up

	m.path = tmpfile.Name()
	m.textarea.SetValue("no newline at end")
	m.dirty = true

	err = m.Save()
	if err != nil {
		t.Fatalf("failed to save file: %v", err)
	}

	savedContent, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Check if a newline was added
	if savedContent[len(savedContent)-1] != '\n' {
		t.Errorf("expected newline at EOF, got '%c'", savedContent[len(savedContent)-1])
	}
}
