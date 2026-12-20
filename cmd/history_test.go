package cmd

import (
	"testing"

	"github.com/myerscode/ship/internal/git"
	"github.com/stretchr/testify/assert"
)

func TestTagColumnWidthFitsTheLongestTag(t *testing.T) {
	tags := []git.TagInfo{{Tag: "v1.0.0"}, {Tag: "v10.20.30-rc.10"}, {Tag: "v2.0.0"}}

	assert.GreaterOrEqual(t, tagColumnWidth(tags), len("v10.20.30-rc.10"))
	assert.GreaterOrEqual(t, tagColumnWidth(nil), len("Tag"), "never narrower than the header")
}
