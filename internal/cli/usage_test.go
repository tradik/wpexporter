package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failingTree is a command tree whose only command fails after it has started.
func failingTree(output *bytes.Buffer, args ...string) *cobra.Command {
	root := &cobra.Command{Use: "tool"}
	root.AddCommand(&cobra.Command{
		Use:  "export",
		RunE: func(*cobra.Command, []string) error { return errors.New("the site refused") },
	})
	root.SetOut(output)
	root.SetErr(output)
	root.SetArgs(args)
	UsageOnlyForUsageErrors(root)

	return root
}

// A run that failed against the site ends with its error, not with a page of
// flags that suggests the flags were wrong (#92).
func TestARuntimeErrorPrintsNoUsage(t *testing.T) {
	var output bytes.Buffer

	err := failingTree(&output, "export").Execute()

	require.Error(t, err)
	assert.NotContains(t, output.String(), "Usage:")
}

// A mistyped flag still gets the usage text: that is the mistake it answers.
func TestAFlagErrorStillPrintsUsage(t *testing.T) {
	var output bytes.Buffer

	err := failingTree(&output, "export", "--no-such-flag").Execute()

	require.Error(t, err)
	assert.Contains(t, output.String(), "Usage:")
}
