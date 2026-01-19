package superProductivity

import (
	"os"
	"testing"

	"code.vikunja.io/api/pkg/log"
)

func TestMain(m *testing.M) {
	// Initialize logger for tests
	log.InitLogger()

	os.Exit(m.Run())
}
