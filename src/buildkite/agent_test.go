package buildkite_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cultureamp/example-go-buildkite-plugin/buildkite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeBuildkiteAgent puts a stand-in `buildkite-agent` first on PATH. It records
// its arguments and stdin, then exits with exitCode.
func fakeBuildkiteAgent(t *testing.T, exitCode string) (string, string) {
	t.Helper()

	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	stdinFile := filepath.Join(dir, "stdin")

	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > \"" + argsFile + "\"\n" +
		"cat > \"" + stdinFile + "\"\n" +
		"exit " + exitCode + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "buildkite-agent"), []byte(script), 0o700)) //nolint:gosec // test stub must be executable

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	return argsFile, stdinFile
}

func TestAnnotatePassesMessageAndFlagsToAgent(t *testing.T) {
	argsFile, stdinFile := fakeBuildkiteAgent(t, "0")

	err := (&buildkite.Agent{}).Annotate(context.Background(), "hello world", "info", "example-ctx")

	require.NoError(t, err)

	args, err := os.ReadFile(argsFile) //nolint:gosec // path is a test temp file
	require.NoError(t, err)
	assert.Equal(t, "annotate\n--style\ninfo\n--context\nexample-ctx\n", string(args), "agent should get annotate flags")

	stdin, err := os.ReadFile(stdinFile) //nolint:gosec // path is a test temp file
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(stdin), "message should reach the agent on stdin")
}

func TestAnnotateReturnsErrorWhenAgentFails(t *testing.T) {
	fakeBuildkiteAgent(t, "3")

	err := (&buildkite.Agent{}).Annotate(context.Background(), "msg", "info", "ctx")

	require.Error(t, err, "a failing agent must not look like a successful annotation")
	assert.Contains(t, err.Error(), "exit status 3")
}

func TestAnnotateReturnsErrorWhenAgentMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	err := (&buildkite.Agent{}).Annotate(context.Background(), "msg", "info", "ctx")

	require.Error(t, err, "missing buildkite-agent must fail the step")
}
