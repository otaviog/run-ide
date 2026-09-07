package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"run-ide/internal/catch2"
)

// TestPicker lets the user choose which Catch2 test cases to run.
//
// It is TargetPicker with a set instead of a single choice: the cursor still
// walks one list, but every row carries a checkbox and enter accepts all of
// them at once. Read TargetPicker first — it is the same three methods.
type TestPicker struct {
	cases    []catch2.TestCase
	selected map[int]bool
	cursor   int
	accepted bool
	quit     bool
}

func NewTestPicker(cases []catch2.TestCase) TestPicker {
	return TestPicker{cases: cases, selected: make(map[int]bool, len(cases))}
}

// RunTestPicker shows the picker and blocks until the user accepts or quits.
// A nil result means the user quit without choosing anything.
func RunTestPicker(cases []catch2.TestCase) ([]string, error) {
	if len(cases) == 0 {
		return nil, fmt.Errorf("no test cases to choose from")
	}

	final, err := tea.NewProgram(NewTestPicker(cases)).Run()
	if err != nil {
		return nil, fmt.Errorf("run test picker: %w", err)
	}

	picker, ok := final.(TestPicker)
	if !ok {
		return nil, fmt.Errorf("test picker returned an unexpected model %T", final)
	}
	if !picker.accepted {
		return nil, nil
	}

	return picker.SelectedNames(), nil
}

func (m TestPicker) Init() tea.Cmd {
	return nil
}

// Update handles one message and returns the model the next frame will see.
//
// Watch the receiver: it is a value, so writing to m only changes this copy.
// The copy you RETURN is the one the next frame sees. The exception is
// m.selected: a map header is copied, but the buckets are shared, so writes
// through it are visible everywhere.
func (m TestPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	// tea.KeySpace stringifies to " ", not "space".
	switch keyMsg.String() {
	case "ctrl+c", "q", "esc":
		m.quit = true
		return m, tea.Quit

	case "up", "k":
		m.cursor = wrap(m.cursor-1, len(m.cases))

	case "down", "j":
		m.cursor = wrap(m.cursor+1, len(m.cases))

	case " ":
		m.selected[m.cursor] = !m.selected[m.cursor]

	case "a":
		// Untoggling writes false rather than deleting, so len(m.selected) is
		// not the count of chosen rows.
		selectAll := len(m.SelectedNames()) < len(m.cases)
		for i := range m.cases {
			m.selected[i] = selectAll
		}

	case "enter":
		// Enter with nothing ticked runs the row under the cursor.
		if len(m.SelectedNames()) == 0 {
			m.selected[m.cursor] = true
		}
		m.accepted = true
		return m, tea.Quit
	}

	return m, nil
}

func (m TestPicker) View() string {
	if m.accepted || m.quit {
		return ""
	}

	chosen := m.SelectedNames()

	var view strings.Builder
	view.WriteString(titleStyle.Render(fmt.Sprintf("Select test cases (%d selected)", len(chosen))))
	view.WriteString("\n\n")

	for i, testCase := range m.cases {
		view.WriteString(renderCheck(m.selected[i]))
		view.WriteString(renderRow(testCase.Name, i == m.cursor))
		if len(testCase.Tags) > 0 {
			view.WriteString(" ")
			view.WriteString(tagStyle.Render(formatTags(testCase.Tags)))
		}
		view.WriteString("\n")
	}

	view.WriteString(helpStyle.Render("↑/k up · ↓/j down · space toggle · a all · enter run · q quit"))
	return view.String()
}

// SelectedNames lists the chosen test names in list order. It walks the cases
// rather than the map because map iteration order is random in Go, and the
// order here ends up on the Catch2 command line.
func (m TestPicker) SelectedNames() []string {
	names := make([]string, 0, len(m.selected))
	for i, testCase := range m.cases {
		if m.selected[i] {
			names = append(names, testCase.Name)
		}
	}

	return names
}

func renderCheck(selected bool) string {
	if selected {
		return cursorStyle.Render("[x] ")
	}
	return dimStyle.Render("[ ] ")
}

func formatTags(tags []string) string {
	return "[" + strings.Join(tags, "][") + "]"
}
