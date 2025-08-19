package changelog

import (
	"testing"

	"shipit/internal/git"

	"github.com/stretchr/testify/assert"
)

func TestNewGenerator(t *testing.T) {
	repo := &git.Repository{Path: "/test/path"}
	generator := NewGenerator(repo)

	assert.NotNil(t, generator)
	assert.Equal(t, repo, generator.repo)
}
