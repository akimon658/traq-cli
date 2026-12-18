package view

import (
	"bytes"
	"testing"
	"time"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/domain/auth"
)

func TestWriteAuthStatus(t *testing.T) {
	t.Parallel()

	t.Run("bot", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		assert.NoError(
			t,
			WriteAuthStatus(&buf, "https://example.com", auth.SourceEnv, auth.Token{
				Method:   optional.Some(auth.MethodBot),
				UserID:   "user-id",
				UserName: "BOT_x",
				UserBot:  true,
			}),
		)
		out := buf.String()
		assert.Contains(t, out, "origin: https://example.com")
		assert.Contains(t, out, "source: environment")
		assert.Contains(t, out, "method: bot")
		assert.Contains(t, out, "user: @BOT_x")
		assert.Contains(t, out, "userId: user-id")
		assert.NotContains(t, out, `"origin"`)
		assert.NotContains(t, out, "scopes:")
	})

	t.Run("oauth", func(t *testing.T) {
		t.Parallel()
		expires := time.Date(2026, 10, 18, 10, 0, 0, 0, time.UTC)
		var buf bytes.Buffer
		assert.NoError(
			t,
			WriteAuthStatus(
				&buf,
				"https://example.com",
				auth.SourceKeychain,
				auth.Token{
					Method:    optional.Some(auth.MethodOAuth),
					Scope:     []auth.Scope{auth.ScopeRead},
					UserID:    "user-id",
					UserName:  "alice",
					ExpiresAt: expires,
				},
			),
		)
		out := buf.String()
		assert.Contains(t, out, "method: oauth")
		assert.Contains(t, out, "scopes: read")
		assert.Contains(t, out, "expiresAt: 2026-10-18T10:00:00Z")
	})
}

func TestAuthStatusMethod(t *testing.T) {
	t.Parallel()
	assert.Equal(
		t,
		"bot",
		AuthStatusMethod(&auth.Token{Method: optional.Some(auth.MethodBot), UserBot: true}),
	)
	assert.Equal(t, "oauth", AuthStatusMethod(&auth.Token{Method: optional.Some(auth.MethodOAuth)}))
	assert.Equal(t, "", AuthStatusMethod(&auth.Token{}))
}

func TestWriteLoginSuccess(t *testing.T) {
	t.Parallel()

	t.Run("bot", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		err := WriteLoginSuccess(&buf, auth.Token{
			Method:   optional.Some(auth.MethodBot),
			UserName: "BOT_x",
			UserBot:  true,
		}, auth.SourceKeychain)
		assert.NoError(t, err)
		assert.Equal(
			t,
			"signed in: @BOT_x (bot)\nstorage: keychain\n",
			buf.String(),
		)
	})

	t.Run("oauth", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		err := WriteLoginSuccess(&buf, auth.Token{
			Method:   optional.Some(auth.MethodOAuth),
			UserName: "alice",
		}, auth.SourceFile)
		assert.NoError(t, err)
		assert.Equal(
			t,
			"signed in: @alice (user)\nstorage: file\n",
			buf.String(),
		)
	})
}

func TestWriteLoginSuccessWithScopes(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := WriteLoginSuccessWithScopes(&buf, auth.Token{
		Method:   optional.Some(auth.MethodOAuth),
		UserName: "alice",
		Scope:    []auth.Scope{auth.ScopeRead, auth.ScopeWrite},
	}, auth.SourceKeychain)
	assert.NoError(t, err)
	assert.Equal(
		t,
		"signed in: @alice (user) scopes: read,write\nstorage: keychain\n",
		buf.String(),
	)
}

func TestMethodLabel(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "bot", MethodLabel(optional.Some(auth.MethodOAuth), true))
	assert.Equal(t, "user", MethodLabel(optional.Some(auth.MethodOAuth), false))
	assert.Equal(t, "unknown", MethodLabel(optional.None[auth.Method](), false))
	assert.Equal(t, "unknown", MethodLabel(optional.Some(auth.MethodBot), false))
}
