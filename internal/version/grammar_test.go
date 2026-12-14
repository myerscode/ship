package version

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_SemVerGrammar(t *testing.T) {
	for _, ok := range []string{"0.0.0", "10.20.30", "1.0.0-0", "1.0.0-alpha.0", "1.0.0-0a", "1.0.0-x.7.z.92", "1.0.0+001"} {
		_, err := Parse(ok)
		assert.NoError(t, err, ok)
	}
	for _, bad := range []string{"01.0.0", "1.02.0", "1.0.03", "1.0.0-01", "1.0.0-rc.01", "v01.0.0", "1.0.0-", "1.0.0-a..b"} {
		_, err := Parse(bad)
		assert.Error(t, err, bad)
	}
}
