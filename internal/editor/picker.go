package editor

import (
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// PickerModel is a tea.Model for a fuzzy file picker.
type PickerModel struct {
	list     list.Model
	quitting bool
	selectedFile string
}

// NewPicker creates a new PickerModel.
func NewPicker() PickerModel {
	// TODO: Implement finding git root or current working directory
	root := "." // Placeholder

	var items []list.Item
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Ignore errors for now
		}
		if !info.IsDir() {
			items = append(items, listItem(path))
		}
		return nil
	})

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Open File"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)

	return PickerModel{list: l}
}

// Init initializes the picker model.
func (m PickerModel) Init() tea.Cmd {
	return nil
}

// Update updates the picker model.
func (m PickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			i, ok := m.list.SelectedItem().(listItem)
			if ok {
				m.selectedFile = string(i)
			}
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View renders the picker model.
func (m PickerModel) View() string {
	if m.quitting {
		return ""
	}
	return m.list.View()
}

// SelectedFile returns the path of the selected file.
func (m PickerModel) SelectedFile() string {
	return m.selectedFile
}

type listItem string

func (i listItem) FilterValue() string { return string(i) }
func (i listItem) Title() string       { return string(i) }
func (i listItem) Description() string  { return "" }
