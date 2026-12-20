package prompt

import (
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// confirmModel represents the state of our confirmation prompt
type confirmModel struct {
	message     string
	details     []string
	showDetails bool
	confirmed   bool
	cancelled   bool
	keys        confirmKeyMap
}

// confirmKeyMap defines the key bindings for the confirmation prompt
type confirmKeyMap struct {
	Yes    key.Binding
	No     key.Binding
	Quit   key.Binding
	Accept key.Binding
}

// DefaultConfirmKeyMap returns the default key bindings
func DefaultConfirmKeyMap() confirmKeyMap {
	return confirmKeyMap{
		Yes: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y", "yes"),
		),
		No: key.NewBinding(
			key.WithKeys("n", "N"),
			key.WithHelp("n", "no"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c", "esc"),
			key.WithHelp("q", "quit"),
		),
		Accept: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "confirm"),
		),
	}
}

// newConfirmModel creates a new confirmation model
func newConfirmModel(message string, details []string) confirmModel {
	return confirmModel{
		message:     message,
		details:     details,
		showDetails: len(details) > 0,
		keys:        DefaultConfirmKeyMap(),
	}
}

// Init implements tea.Model
func (m confirmModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Yes):
			m.confirmed = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.No):
			m.cancelled = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Quit):
			m.cancelled = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Accept):
			// Default to "no" on enter
			m.cancelled = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model
func (m confirmModel) View() string {
	var b strings.Builder

	// Styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12"))

	detailStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		MarginLeft(2)

	promptStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("11"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		MarginTop(1)

	// Title/Message
	if m.showDetails {
		b.WriteString(titleStyle.Render(m.message))
		b.WriteString("\n\n")

		// Details
		for _, detail := range m.details {
			b.WriteString(detailStyle.Render("• " + detail))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Prompt
	prompt := m.message
	if m.showDetails {
		prompt = "Do you want to proceed?"
	}
	b.WriteString(promptStyle.Render(prompt + " "))

	// Options
	yesStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	noStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

	b.WriteString("(")
	b.WriteString(yesStyle.Render("y"))
	b.WriteString("/")
	b.WriteString(noStyle.Render("N"))
	b.WriteString("): ")

	// Help
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("Press y for yes, n for no, or q to quit"))

	return b.String()
}

// BubblesConfirm shows a bubbles-based confirmation prompt.
// This should only be called when user interaction is needed (auto-approve
// is handled by the caller in prompt.go).
func BubblesConfirm(message string) (bool, error) {
	return runConfirm(newConfirmModel(message, nil))
}

// BubblesConfirmWithDetails shows a bubbles-based confirmation prompt with details.
// This should only be called when user interaction is needed (auto-approve
// is handled by the caller in prompt.go).
func BubblesConfirmWithDetails(title string, details []string) (bool, error) {
	return runConfirm(newConfirmModel(title, details))
}

// confirmOutput is where the prompt is drawn. It is stderr so command output on stdout
// (`ship release > out.txt`) stays clean and the prompt stays visible. confirmInput nil
// means the terminal on stdin. Both are replaceable in tests.
var (
	confirmOutput io.Writer = os.Stderr
	confirmInput  io.Reader
)

// runConfirm runs the prompt and reports whether the user confirmed.
func runConfirm(model confirmModel) (bool, error) {
	opts := []tea.ProgramOption{tea.WithOutput(confirmOutput)}
	if confirmInput != nil {
		opts = append(opts, tea.WithInput(confirmInput))
	}
	finalModel, err := tea.NewProgram(model, opts...).Run()
	if err != nil {
		return false, err
	}

	m, ok := finalModel.(confirmModel)
	return ok && m.confirmed, nil
}
