package services

import (
	"os"
	"testing"

	"github.com/myerscode/ship/internal/testutil/gitenv"
)

func TestMain(m *testing.M) { os.Exit(gitenv.Run(m)) }
