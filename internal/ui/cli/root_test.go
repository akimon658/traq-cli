package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/foundation/config"
)

// TestCommandAliases は複数形のエイリアスが単数形の正式名に解決されることを確認する。
func TestCommandAliases(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"users":    "user",
		"channels": "channel",
		"messages": "message",
		"files":    "file",
	}
	for alias, want := range cases {
		alias, want := alias, want
		t.Run(alias, func(t *testing.T) {
			t.Parallel()
			cmd, _, err := newRootCmd(config.NewEnv, nil).Find([]string{alias})
			if assert.NoError(t, err) && assert.NotNil(t, cmd) {
				assert.Equal(t, want, cmd.Name())
			}
		})
	}
}
