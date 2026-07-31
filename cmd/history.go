package cmd

import (
	"fmt"

	"ship/internal/git"
	"ship/internal/support/config"
	"ship/internal/support/logger"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show release history in an interactive table",
	Long: `Display all semver tags in an interactive table showing tag name, committer,
date, and commit hash. Press 'q' to exit.`,
	RunE: runHistory,
}

func init() {
	rootCmd.AddCommand(historyCmd)
}

// maxHistoryTableHeight is the maximum number of visible rows in the history table.
const maxHistoryTableHeight = 20

// historyModel represents the Bubble Tea model for the history table
type historyModel struct {
	table table.Model
}

func (m historyModel) Init() tea.Cmd {
	return nil
}

func (m historyModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m historyModel) View() string {
	baseStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240"))

	return baseStyle.Render(m.table.View()) + "\n\nPress 'q' to quit\n"
}

func runHistory(cmd *cobra.Command, args []string) error {
	cfg := config.GetCommonConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	logger.Info("Fetching tag history", "directory", cfg.Directory)

	gitSvc := git.NewService(git.Config{
		Path:      cfg.Directory,
		SigningKey: cfg.SigningKey,
	})

	tagInfos, err := gitSvc.GetTagHistory()
	if err != nil {
		return fmt.Errorf("failed to get tag history: %w", err)
	}

	if len(tagInfos) == 0 {
		logger.Info("No tags found in repository")
		return nil
	}

	columns := []table.Column{
		{Title: "Tag", Width: 12},
		{Title: "Committer", Width: 18},
		{Title: "Email", Width: 22},
		{Title: "Release Date", Width: 30},
		{Title: "Hash", Width: 10},
	}

	rows := make([]table.Row, len(tagInfos))
	for i, info := range tagInfos {
		rows[i] = table.Row{info.Tag, info.Committer, info.CommitterEmail, info.Date, info.Hash}
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(min(len(rows)+2, maxHistoryTableHeight)),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	m := historyModel{table: t}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("failed to run table interface: %w", err)
	}

	return nil
}
