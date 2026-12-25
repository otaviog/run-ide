package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// TextPrompt asks the user to type a value.
type TextPrompt struct {
	title    string
	text     string
	accepted bool
	quit     bool
}

// RunTextPrompt shows the prompt and blocks until the user accepts or quits.
// The empty string means the user quit: an empty value cannot be accepted.
func RunTextPrompt(title string) (string, error) {
	final, err := tea.NewProgram(TextPrompt{title: title}).Run()
	if err != nil {
		return "", fmt.Errorf("run text prompt: %w", err)
	}

	prompt, ok := final.(TextPrompt)
	if !ok {
		return "", fmt.Errorf("text prompt returned an unexpected model %T", final)
	}
	if !prompt.accepted {
		return "", nil
	}
	return prompt.text, nil
}

func (m TextPrompt) Init() tea.Cmd {
	return nil
}

func (m TextPrompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.quit = true
		return m, tea.Quit

	case tea.KeyEnter:
		if m.text != "" {
			m.accepted = true
			return m, tea.Quit
		}

	case tea.KeyBackspace:
		if runes := []rune(m.text); len(runes) > 0 {
			m.text = string(runes[:len(runes)-1])
		}

	case tea.KeyRunes, tea.KeySpace:
		m.text += string(keyMsg.Runes)
	}
	return m, nil
}

func (m TextPrompt) View() string {
	if m.accepted || m.quit {
		return ""
	}
	return titleStyle.Render(m.title) + "\n\n" +
		cursorStyle.Render("> ") + m.text + cursorStyle.Render("█") + "\n" +
		helpStyle.Render("enter confirm · esc quit")
}
