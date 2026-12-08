package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validBase is a configuration that passes Validate, for a test to break one field of.
func validBase(t *testing.T) *Config {
	t.Helper()
	c := DefaultConfig()
	c.URL = "https://example.com"
	require.NoError(t, c.Validate())
	return c
}

// Validate refuses a frontmatter style outside nested/flat, and negative limits of every kind.
func TestValidate_FrontmatterStyleAndLimits(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(c *Config)
		wantErr string
	}{
		{"frontmatter style", func(c *Config) { c.FrontmatterStyle = "yaml" }, "frontmatter_style"},
		{"negative limit", func(c *Config) { c.Limit = -1 }, "cannot be negative"},
		{"negative limit per type", func(c *Config) { c.LimitPerType = -2 }, "cannot be negative"},
		{"negative limit for one kind", func(c *Config) { c.LimitByType = map[string]int{"posts": 3, "media": -1} }, `limit for "media"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validBase(t)
			tt.mutate(c)
			assert.ErrorContains(t, c.Validate(), tt.wantErr)
		})
	}

	c := validBase(t)
	c.FrontmatterStyle = "flat"
	c.LimitByType = map[string]int{"posts": 0, "media": 4}
	assert.NoError(t, c.Validate())
}

// FlatFrontmatter is true for the flat style only.
func TestFlatFrontmatter(t *testing.T) {
	c := &Config{FrontmatterStyle: "flat"}
	assert.True(t, c.FlatFrontmatter())
	c.FrontmatterStyle = "nested"
	assert.False(t, c.FlatFrontmatter())
}

// A target that does not parse is never treated as the same host, so credentials stay home.
func TestIsSameHost_UnparsableTarget(t *testing.T) {
	c := &Config{URL: "https://blog.example.com"}
	assert.False(t, c.IsSameHost("http://[::1"))
}

// A config file whose values do not fit their fields is reported as a decoding error.
func TestLoadConfig_ValueOfWrongType(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("url: https://example.com\nconcurrent: many\n"), 0o600))

	_, err := LoadConfig(file)
	assert.ErrorContains(t, err, "error unmarshaling config")
}
