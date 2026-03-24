package changelog

import (
	"testing"

	"ship/internal/git"

	"github.com/stretchr/testify/assert"
)

func TestNewGenerator(t *testing.T) {
	svc := git.NewService(git.Config{Path: "/test/path"})
	generator := NewGenerator(svc)

	assert.NotNil(t, generator)
	assert.Equal(t, svc, generator.git)
}
