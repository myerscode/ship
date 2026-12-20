package cmd

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/myerscode/ship/internal/git"
	"github.com/myerscode/ship/internal/support/config"
	"github.com/myerscode/ship/internal/support/logger"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show release history in an interactive table",
	Long: `Display all semver tags in an interactive table showing tag name, author,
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

// printHistoryPlain writes the tags as a plain tab-aligned table, for output that is not a terminal.
func printHistoryPlain(w io.Writer, tags []git.TagInfo) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "TAG\tAUTHOR\tEMAIL\tDATE\tHASH")
	for _, info := range tags {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", info.Tag, info.Author, info.AuthorEmail, info.Date, info.Hash)
	}
	_ = tw.Flush()
}

// tagColumnWidth sizes the Tag column from the longest tag, so v10.20.30-rc.10 is not cut.
func tagColumnWidth(tags []git.TagInfo) int {
	width := len("Tag")
	for _, info := range tags {
		width = max(width, lipgloss.Width(info.Tag))
	}
	return width
}

func runHistory(cmd *cobra.Command, args []string) error {
	cfg := config.GetCommonConfig()

	if err := cfg.ValidateDirectory(); err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	logger.Info("Fetching tag history", "directory", cfg.Directory)

	gitSvc := git.NewService(git.Config{
		Path:       cfg.Directory,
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

	if !term.IsTerminal(int(os.Stdout.Fd())) {
		printHistoryPlain(os.Stdout, tagInfos)
		return nil
	}

	columns := []table.Column{
		{Title: "Tag", Width: tagColumnWidth(tagInfos)},
		{Title: "Author", Width: 18},
		{Title: "Email", Width: 22},
		{Title: "Date", Width: 30},
		{Title: "Hash", Width: 10},
	}

	rows := make([]table.Row, len(tagInfos))
	for i, info := range tagInfos {
		rows[i] = table.Row{info.Tag, info.Author, info.AuthorEmail, info.Date, info.Hash}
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
