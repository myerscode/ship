package cmd

import (
	"fmt"
	"os"

	"ship/internal/git"
	"ship/internal/services"
	"ship/internal/support/logger"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

// historyCmd represents the history command
var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show release history in a table",
	Long: `History displays all git tags in chronological order (latest first) 
in an interactive table showing the tag name, committer, email, date, and commit hash.

The table is interactive and allows you to scroll through the tag history.
Press 'q' or 'Ctrl+C' to exit the table view.

Examples:
  # Show tag history
  ship history

  # Show tag history for a specific directory
  ship history --directory /path/to/repo`,
	Run: runHistory,
}

func init() {
	rootCmd.AddCommand(historyCmd)
}

// TagInfo represents information about a git tag
type TagInfo struct {
	Tag            string
	Committer      string
	CommitterEmail string
	Hash           string
	Date           string
}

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

func runHistory(cmd *cobra.Command, args []string) {
	// Get configuration
	config := services.GetCommonConfig()

	// Validate directory
	if err := config.ValidateDirectory(); err != nil {
		logger.Error("Invalid directory", "error", err)
		os.Exit(1)
	}

	logger.Info("Fetching tag history", "directory", config.Directory)

	// Initialize repository service
	gitSvc := git.NewService(git.Config{
		Path:       config.Directory,
		SigningKey: config.SigningKey,
	})

	// Get tag information
	tagInfos, err := getTagHistory(gitSvc)
	if err != nil {
		logger.Error("Failed to get tag history", "error", err)
		os.Exit(1)
	}

	if len(tagInfos) == 0 {
		logger.Info("No tags found in repository")
		return
	}

	// Create table columns
	columns := []table.Column{
		{Title: "Tag", Width: 12},
		{Title: "Committer", Width: 18},
		{Title: "Email", Width: 22},
		{Title: "Release Date", Width: 30},
		{Title: "Hash", Width: 10},
	}

	// Convert tag info to table rows
	rows := make([]table.Row, len(tagInfos))
	for i, info := range tagInfos {
		rows[i] = table.Row{info.Tag, info.Committer, info.CommitterEmail, info.Date, info.Hash}
	}

	// Create table
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(min(len(rows)+2, 20)), // Limit height to 20 rows max
	)

	// Style the table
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
		logger.Error("Failed to run table interface", "error", err)
		os.Exit(1)
	}
}

// getTagHistory retrieves tag information sorted by date (latest first)
func getTagHistory(gitSvc *git.Service) ([]TagInfo, error) {
	// Get all tags from the repository
	versions, err := gitSvc.GetAllTags()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	if len(versions) == 0 {
		return nil, fmt.Errorf("no tags found in repository. Create some tags first using 'shipit bump'")
	}

	// Get detailed information for each tag
	var tagInfos []TagInfo

	for i := len(versions) - 1; i >= 0; i-- { // Reverse order for latest first
		v := versions[i]
		tagName := v.VersionString()

		commit, err := gitSvc.GetVersionTagCommitInfo(v)
		if err != nil {
			logger.Warn("Failed to get commit info for tag", "tag", tagName, "error", err)
			tagInfos = append(tagInfos, TagInfo{
				Tag:            tagName,
				Committer:      "unknown",
				CommitterEmail: "unknown",
				Hash:           "unknown",
				Date:           "unknown",
			})
			continue
		}

		tagInfos = append(tagInfos, TagInfo{
			Tag:            tagName,
			Committer:      commit.Author,
			CommitterEmail: commit.AuthorEmail,
			Hash:           commit.Hash[:8], // Short hash
			Date:           commit.Date,
		})
	}

	return tagInfos, nil
}
