package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// TargetPicker lets the user choose one name from a list: a target of the
// project, or the value of an argument.
//
// This is the reference model: read it before writing TestPicker. Bubble Tea
// follows the Elm architecture, three methods and nothing else:
//
//	Init   - the command to run before the first frame
//	Update - given a message, return the NEW model and any command to run
//	View   - render the current model to a string
//
// Note the value receivers. Bubble Tea owns the model and threads it through
// the loop by value: Update mutates its own copy and RETURNS it, and the
// returned value is what the next frame sees. A pointer receiver here would
// still compile, but writing to the model without returning it silently does
// nothing. That is the same copy-semantics trap as DapServer.seq, wearing a
// different hat.
type TargetPicker struct {
	title  string
	names  []string
	cursor int
	chosen string
	quit   bool
	height int // Terminal rows, 0 until the first tea.WindowSizeMsg.
}

func NewTargetPicker(title string, names []string) TargetPicker {
	return TargetPicker{title: title, names: names}
}

// RunTargetPicker shows the picker and blocks until the user chooses or quits.
// The empty string means the user quit without choosing.
func RunTargetPicker(names []string) (string, error) {
	if len(names) == 0 {
		return "", fmt.Errorf("no targets to choose from")
	}
	return RunChoicePicker("Select a target", sortedNames(names))
}

// RunChoicePicker is RunTargetPicker for any list of names. It keeps their
// order, since the first default of an argument is the preferred one.
func RunChoicePicker(title string, names []string) (string, error) {
	final, err := tea.NewProgram(NewTargetPicker(title, names)).Run()
	if err != nil {
		return "", fmt.Errorf("run picker: %w", err)
	}

	// Run returns the model as a tea.Model interface, so it has to be asserted
	// back to the concrete type to read the choice out of it.
	picker, ok := final.(TargetPicker)
	if !ok {
		return "", fmt.Errorf("picker returned an unexpected model %T", final)
	}

	return picker.chosen, nil
}

func (m TargetPicker) Init() tea.Cmd {
	return nil
}

func (m TargetPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = size.Height
		return m, nil
	}

	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "ctrl+c", "q", "esc":
		m.quit = true
		return m, tea.Quit

	case "up", "k":
		m.cursor = wrap(m.cursor-1, len(m.names))

	case "down", "j":
		m.cursor = wrap(m.cursor+1, len(m.names))

	case "enter":
		m.chosen = m.names[m.cursor]
		return m, tea.Quit
	}

	return m, nil
}

func (m TargetPicker) View() string {
	if m.quit || m.chosen != "" {
		return ""
	}

	var view strings.Builder
	view.WriteString(titleStyle.Render(m.title))
	view.WriteString("\n\n")

	first, last := visibleRange(m.cursor, len(m.names), m.height-chromeHeight)
	for i := first; i < last; i++ {
		view.WriteString(renderRow(m.names[i], i == m.cursor))
		view.WriteString("\n")
	}

	view.WriteString(helpStyle.Render("↑/k up · ↓/j down · enter confirm · q quit"))
	return view.String()
}

// wrap moves an index by one step with the ends joined up, so the cursor cycles
// instead of sticking at the first and last rows.
func wrap(index, length int) int {
	if length == 0 {
		return 0
	}
	return ((index % length) + length) % length
}

func renderRow(label string, selected bool) string {
	if selected {
		return cursorStyle.Render("> ") + selectedStyle.Render(label)
	}
	return "  " + dimStyle.Render(label)
}
