package tui

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/otaviog/run-ide/internal/pickermemory"
	"github.com/otaviog/run-ide/internal/unittest"
)

// TestPicker lets the user choose which test cases to run.
//
// It is TargetPicker with a set instead of a single choice, plus a filter: the
// cursor walks the rows the filter lets through, every row carries a checkbox,
// and enter accepts all of the ticked ones at once.
type TestPicker struct {
	cases     []unittest.TestCase
	selected  map[int]bool // Keyed by index in cases, so filtering keeps it.
	visible   []int        // Indexes in cases of the rows matching filter.
	cursor    int          // Index in visible.
	filter    string
	filtering bool // Typing goes to the filter instead of the shortcuts.
	height    int  // Terminal rows, 0 until the first tea.WindowSizeMsg.
	width     int
	accepted  bool
	quit      bool
}

func NewTestPicker(cases []unittest.TestCase) TestPicker {
	picker := TestPicker{cases: cases, selected: make(map[int]bool, len(cases))}
	return picker.withFilter("")
}

// RunTestPicker shows the picker and blocks until the user accepts or quits.
// A nil result means the user quit without choosing anything.
//
// It starts with the tests last accepted under key already ticked. With the
// zero key it neither recalls nor remembers anything.
func RunTestPicker(cases []unittest.TestCase, key pickermemory.Key) ([]string, error) {
	if len(cases) == 0 {
		return nil, fmt.Errorf("no test cases to choose from")
	}

	initial := NewTestPicker(sortedCases(cases)).withSelected(recallTests(key))
	final, err := tea.NewProgram(initial).Run()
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

	names := picker.SelectedNames()
	rememberTests(key, names)
	return names, nil
}

// withSelected returns the picker with the cases called names ticked and the
// cursor on the first of them. Names that no longer exist are ignored.
func (m TestPicker) withSelected(names []string) TestPicker {
	m.selected = make(map[int]bool, len(m.cases))
	m.cursor = 0
	for row, i := range m.visible {
		if !slices.Contains(names, m.cases[i].Name) {
			continue
		}
		if len(m.selected) == 0 {
			m.cursor = row
		}
		m.selected[i] = true
	}
	return m
}

// recallTests returns the tests last accepted under key. The memory is only a
// convenience, so a failure is logged and the picker starts empty.
func recallTests(key pickermemory.Key) []string {
	memory, err := pickermemory.Default()
	if err != nil {
		slog.Warn("Cannot recall the previous test selection", "error", err)
		return nil
	}
	names, err := memory.Recall(key)
	if err != nil {
		slog.Warn("Cannot recall the previous test selection", "error", err)
	}
	return names
}

// rememberTests stores names for the next recallTests. Like there, a failure
// must not keep the tests from running.
func rememberTests(key pickermemory.Key, names []string) {
	memory, err := pickermemory.Default()
	if err == nil {
		err = memory.Remember(key, names)
	}
	if err != nil {
		slog.Warn("Cannot remember the test selection", "error", err)
	}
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
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateList(msg)
	}
	return m, nil
}

func (m TestPicker) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.quit = true
		return m, tea.Quit

	case tea.KeyEnter:
		m.filtering = false

	case tea.KeyEsc:
		m.filtering = false
		m = m.withFilter("")

	case tea.KeyBackspace:
		if runes := []rune(m.filter); len(runes) > 0 {
			m = m.withFilter(string(runes[:len(runes)-1]))
		}

	case tea.KeyUp:
		m.cursor = wrap(m.cursor-1, len(m.visible))

	case tea.KeyDown:
		m.cursor = wrap(m.cursor+1, len(m.visible))

	case tea.KeyRunes, tea.KeySpace:
		m = m.withFilter(m.filter + string(msg.Runes))
	}
	return m, nil
}

func (m TestPicker) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// tea.KeySpace stringifies to " ", not "space".
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		m.quit = true
		return m, tea.Quit

	case "up", "k":
		m.cursor = wrap(m.cursor-1, len(m.visible))

	case "down", "j":
		m.cursor = wrap(m.cursor+1, len(m.visible))

	case "/":
		m.filtering = true

	case " ":
		if len(m.visible) > 0 {
			row := m.visible[m.cursor]
			m.selected[row] = !m.selected[row]
		}

	case "a":
		m.toggleVisible()

	case "enter":
		// Enter with nothing ticked takes the row under the cursor.
		if len(m.SelectedNames()) == 0 {
			if len(m.visible) == 0 {
				return m, nil
			}
			m.selected[m.visible[m.cursor]] = true
		}
		m.accepted = true
		return m, tea.Quit
	}

	return m, nil
}

// withFilter returns the picker showing only the cases whose name or tags
// contain filter, ignoring case.
func (m TestPicker) withFilter(filter string) TestPicker {
	m.filter = filter
	m.cursor = 0
	m.visible = make([]int, 0, len(m.cases))

	needle := strings.ToLower(filter)
	for i, testCase := range m.cases {
		if strings.Contains(strings.ToLower(testCase.Name+" "+formatTags(testCase.Tags)), needle) {
			m.visible = append(m.visible, i)
		}
	}
	return m
}

// toggleVisible ticks every visible row, or unticks them when all already are.
// Rows hidden by the filter keep their state.
func (m TestPicker) toggleVisible() {
	allSelected := true
	for _, row := range m.visible {
		allSelected = allSelected && m.selected[row]
	}
	for _, row := range m.visible {
		m.selected[row] = !allSelected
	}
}

func (m TestPicker) View() string {
	if m.accepted || m.quit {
		return ""
	}

	var view strings.Builder
	view.WriteString(titleStyle.Render(fmt.Sprintf("Select test cases (%d of %d selected)", len(m.SelectedNames()), len(m.cases))))
	view.WriteString("\n")
	view.WriteString(m.renderFilter())
	view.WriteString("\n")

	first, last := visibleRange(m.cursor, len(m.visible), m.height-chromeHeight)
	for i := first; i < last; i++ {
		view.WriteString(m.renderCase(i))
		view.WriteString("\n")
	}

	help := "↑/k up · ↓/j down · space toggle · a all · / filter · enter confirm · q quit"
	if m.filtering {
		help = "type to filter · enter done · esc clear"
	}
	view.WriteString(helpStyle.Render(m.truncate(help)))
	return view.String()
}

func (m TestPicker) renderFilter() string {
	if m.filtering {
		return cursorStyle.Render("/") + m.filter + cursorStyle.Render("█")
	}
	if m.filter != "" {
		return dimStyle.Render(fmt.Sprintf("/%s (%d matching)", m.filter, len(m.visible)))
	}
	return ""
}

func (m TestPicker) renderCase(i int) string {
	testCase := m.cases[m.visible[i]]
	row := renderCheck(m.selected[m.visible[i]]) + renderRow(testCase.Name, i == m.cursor)
	if len(testCase.Tags) > 0 {
		row += " " + tagStyle.Render(formatTags(testCase.Tags))
	}
	return m.truncate(row)
}

// truncate cuts a line at the terminal width. A wrapped line would take two rows
// and break the count visibleRange relies on.
func (m TestPicker) truncate(line string) string {
	if m.width == 0 {
		return line
	}
	return ansi.Truncate(line, m.width, "…")
}

// chromeHeight is the number of rows View uses around the list: title, filter
// or blank line, and the help line with its margin.
const chromeHeight = 4

// visibleRange returns which of count rows to draw when only size of them fit,
// keeping the cursor near the middle. A size below 1 means the terminal height
// is still unknown, and everything is drawn.
func visibleRange(cursor, count, size int) (first, last int) {
	if size < 1 || count <= size {
		return 0, count
	}
	first = min(max(cursor-size/2, 0), count-size)
	return first, first + size
}

// SelectedNames lists the chosen test names in list order. It walks the cases
// rather than the map because map iteration order is random in Go, and the
// order here ends up on the command line of the test binary.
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
