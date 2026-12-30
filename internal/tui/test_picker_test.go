package tui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/otaviog/run-ide/internal/unittest"
)

func samplePicker() TestPicker {
	return NewTestPicker([]unittest.TestCase{
		{Name: "vector capacity grows", Tags: []string{"vector", "growth"}},
		{Name: "plain test with no tags"},
		{Name: "factorial of 0 is 1", Tags: []string{"math"}},
	})
}

func TestTestPickerMovesCursor(t *testing.T) {
	picker := press(t, samplePicker(), "down", "down")
	if picker.cursor != 2 {
		t.Errorf("Expected cursor 2 after two downs, but got: %d", picker.cursor)
	}

	picker = press(t, picker, "j")
	if picker.cursor != 0 {
		t.Errorf("Expected the cursor to wrap to 0, but got: %d", picker.cursor)
	}

	picker = press(t, samplePicker(), "k")
	if picker.cursor != 2 {
		t.Errorf("Expected the cursor to wrap to the last row, but got: %d", picker.cursor)
	}
}

func TestTestPickerTogglesSelection(t *testing.T) {
	picker := press(t, samplePicker(), " ", "down", " ")

	want := []string{"vector capacity grows", "plain test with no tags"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected %v, but got: %v", want, got)
	}

	picker = press(t, picker, " ")
	want = []string{"vector capacity grows"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected space to untoggle, leaving %v, but got: %v", want, got)
	}
}

func TestTestPickerSelectsAndClearsAll(t *testing.T) {
	picker := press(t, samplePicker(), "a")
	if len(picker.SelectedNames()) != 3 {
		t.Errorf("Expected `a` to select all 3 cases, but got: %v", picker.SelectedNames())
	}

	picker = press(t, picker, "a")
	if len(picker.SelectedNames()) != 0 {
		t.Errorf("Expected a second `a` to clear the selection, but got: %v", picker.SelectedNames())
	}
}

// TestTestPickerEnterSelectsCursorRow covers the shortcut: enter with nothing
// ticked runs the test under the cursor.
func TestTestPickerEnterSelectsCursorRow(t *testing.T) {
	picker, cmd := pressOnce(t, press(t, samplePicker(), "down"), "enter")

	if !picker.accepted {
		t.Error("Expected enter to accept the selection")
	}
	if !isQuit(cmd) {
		t.Error("Expected enter to return tea.Quit")
	}

	want := []string{"plain test with no tags"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected %v, but got: %v", want, got)
	}
}

func TestTestPickerQuitDoesNotAccept(t *testing.T) {
	for _, key := range []string{"q", "esc", "ctrl+c"} {
		picker, cmd := pressOnce(t, press(t, samplePicker(), "a"), key)

		if picker.accepted {
			t.Errorf("Expected %q to quit without accepting", key)
		}
		if !isQuit(cmd) {
			t.Errorf("Expected %q to return tea.Quit", key)
		}
	}
}

func press(t *testing.T, picker TestPicker, keys ...string) TestPicker {
	t.Helper()

	for _, key := range keys {
		picker, _ = pressOnce(t, picker, key)
	}

	return picker
}

// pressOnce feeds one key press through Update and asserts the model comes back
// as a TestPicker, the way Bubble Tea's loop would receive it.
func pressOnce(t *testing.T, picker TestPicker, key string) (TestPicker, tea.Cmd) {
	t.Helper()

	model, cmd := picker.Update(keyMsg(key))
	next, ok := model.(TestPicker)
	if !ok {
		t.Fatalf("Expected Update to return a TestPicker, but got: %T", model)
	}

	return next, cmd
}

// keyMsg builds the message Bubble Tea would deliver for a key press.
func keyMsg(key string) tea.KeyMsg {
	switch key {
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
}

// isQuit reports whether cmd is tea.Quit. Commands are functions, so they
// cannot be compared: the only way to identify one is to run it and look at
// the message it produces.
func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}

	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestTestPickerFilter(t *testing.T) {
	// "a" and "q" are shortcuts, but plain text while filtering.
	picker := press(t, samplePicker(), "/", "m", "a", "t", "h", "enter", "a")
	want := []string{"factorial of 0 is 1"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected `a` to select only the filtered case %v, but got: %v", want, got)
	}

	picker = press(t, picker, "/", "esc")
	if len(picker.visible) != 3 {
		t.Errorf("Expected esc to clear the filter, but %d rows are visible", len(picker.visible))
	}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the selection to survive filtering, but got: %v", got)
	}
}

func TestTestPickerNoMatchDoesNotAccept(t *testing.T) {
	picker, _ := pressOnce(t, press(t, samplePicker(), "/", "z", "z", "enter", " "), "enter")
	if picker.accepted {
		t.Error("Expected enter to do nothing without any matching row")
	}
}

func TestTestPickerScrollsToCursor(t *testing.T) {
	cases := make([]unittest.TestCase, 100)
	for i := range cases {
		cases[i].Name = fmt.Sprintf("case-%d %s", i, strings.Repeat("x", 80))
	}
	model, _ := NewTestPicker(cases).Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	picker := press(t, model.(TestPicker), "up")

	view := picker.View()
	if !strings.Contains(view, "case-99 ") {
		t.Errorf("Expected the row under the cursor to be on screen, but got:\n%s", view)
	}
	if lines := strings.Count(view, "\n") + 1; lines > 12 {
		t.Errorf("Expected at most 12 lines, but got %d", lines)
	}
}

func TestTestPickerStartsWithRememberedTests(t *testing.T) {
	picker := samplePicker().withSelected([]string{"deleted test", "factorial of 0 is 1", "plain test with no tags"})
	want := []string{"plain test with no tags", "factorial of 0 is 1"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected %v, but got: %v", want, got)
	}
	if picker.cursor != 1 {
		t.Errorf("Expected the cursor on the first ticked row, but got: %d", picker.cursor)
	}

	// With nothing left to tick, enter still takes the row under the cursor.
	picker = press(t, samplePicker().withSelected([]string{"deleted test"}), "enter")
	want = []string{"vector capacity grows"}
	if got := picker.SelectedNames(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected %v, but got: %v", want, got)
	}
}
