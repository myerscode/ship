package prompt

import (
	"errors"
	"os"

	"github.com/myerscode/ship/internal/support/logger"

	"golang.org/x/term"
)

// ErrNotInteractive is returned when a confirmation is needed but stdin is not a terminal.
var ErrNotInteractive = errors.New("confirmation required but no interactive terminal is available; pass --auto-approve to proceed without prompting")

// isInteractive reports whether prompts can be answered: only stdin matters, because the
// prompt is drawn on stderr. Replaceable in tests.
var isInteractive = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// Confirm prompts the user for confirmation unless auto-approve is enabled.
// It returns false with a nil error when the user declines, and an error when
// no prompt could be shown.
func Confirm(message string, autoApprove bool) (bool, error) {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping confirmation", "message", message)
		return true, nil
	}
	if !isInteractive() {
		return false, ErrNotInteractive
	}

	return runConfirm(newConfirmModel(message, nil))
}

// ConfirmWithDetails prompts the user with detailed information before confirmation
func ConfirmWithDetails(title string, details []string, autoApprove bool) (bool, error) {
	if autoApprove {
		logger.Debug("Auto-approve enabled, skipping detailed confirmation", "title", title)
		return true, nil
	}
	if !isInteractive() {
		return false, ErrNotInteractive
	}

	return runConfirm(newConfirmModel(title, details))
}
