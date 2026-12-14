package changelog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyNoLoss_LinkedSevenCharHashWithoutRepositoryURL(t *testing.T) {
	in := "# Changelog\n\n## [0.8.0] - 2020-01-01\n\n### Fixes\n\n- Rupert fix ([abc1234](http://example.test/commit/abc1234))\n"
	parsed, err := Parse(in)
	require.NoError(t, err)
	out, err := Render(DefaultTemplate(), NewChangelogData(parsed.Header, parsed.Entries))
	require.NoError(t, err)
	assert.NoError(t, VerifyNoLoss(parsed, in, out))
}
