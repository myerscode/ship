package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvalidSigningKeyRejectedBeforeAnyWrite(t *testing.T) {
	taggedRepo(t)
	commitFile(t, "Rupert.txt", "feat: Rupert")

	for _, cmd := range []string{"bump", "release"} {
		for _, dry := range []bool{true, false} {
			args := []string{cmd, "--signing-key", "bad;key", "--auto-approve"}
			if dry {
				args = append(args, "--dry-run")
			}
			_, err := runRoot(t, args...)
			require.Error(t, err, args)
			assert.Contains(t, err.Error(), "invalid signing key", args)
		}
	}
	assert.NoFileExists(t, "CHANGELOG.md")
}
