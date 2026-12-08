package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mainChildEnv = "WPEXPORTER_TEST_MAIN_CHILD"

// Main exits 1 and prints "Error: ..." on stderr when the command fails; it runs as a child process because it calls os.Exit.
func TestMain_FailingCommandExitsOne(t *testing.T) {
	if os.Getenv(mainChildEnv) == "1" {
		Main(func() error { return errors.New("boom") })
		return // not reached: Main exits
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMain_FailingCommandExitsOne$") // #nosec G204 -- re-runs this test binary
	cmd.Env = append(os.Environ(), mainChildEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 1, exitErr.ExitCode())
	assert.Contains(t, stderr.String(), "Error: boom")
}

// Main exits 0 when the command succeeds.
func TestMain_SucceedingCommandExitsZero(t *testing.T) {
	if os.Getenv(mainChildEnv) == "2" {
		Main(func() error { return nil })
		return // not reached: Main exits
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMain_SucceedingCommandExitsZero$") // #nosec G204 -- re-runs this test binary
	cmd.Env = append(os.Environ(), mainChildEnv+"=2")

	assert.NoError(t, cmd.Run())
}
