package auth

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseCallback(t *testing.T) {
	t.Parallel()

	t.Run("full URL", func(t *testing.T) {
		t.Parallel()
		code, state, denied, err := ParseCallback(
			"http://127.0.0.1/callback?code=c&state=s&scope=read",
		)
		assert.NoError(t, err)
		assert.Nil(t, denied)
		assert.Equal(t, "c", code)
		assert.Equal(t, "s", state)
	})

	t.Run("query string", func(t *testing.T) {
		t.Parallel()
		code, state, denied, err := ParseCallback("code=c&state=s")
		assert.NoError(t, err)
		assert.Nil(t, denied)
		assert.Equal(t, "c", code)
		assert.Equal(t, "s", state)
	})

	t.Run("leading question mark", func(t *testing.T) {
		t.Parallel()
		code, state, denied, err := ParseCallback("?code=c")
		assert.NoError(t, err)
		assert.Nil(t, denied)
		assert.Equal(t, "c", code)
		assert.Empty(t, state)
	})

	t.Run("denied", func(t *testing.T) {
		t.Parallel()
		_, _, denied, err := ParseCallback(
			"http://127.0.0.1/callback?error=access_denied&state=s",
		)
		assert.NoError(t, err)
		if assert.NotNil(t, denied) {
			assert.Contains(t, denied.Error(), "authorization was denied (access_denied)")
		}

		_, _, denied, _ = ParseCallback(
			"http://127.0.0.1/callback?error=access_denied&error_description=no",
		)
		if assert.NotNil(t, denied) {
			assert.Contains(t, denied.Error(), "access_denied: no")
		}
	})
}

func TestManualSessionJSON(t *testing.T) {
	t.Parallel()

	t.Run("unknown scope rejected", func(t *testing.T) {
		t.Parallel()
		var got ManualSession
		err := json.Unmarshal([]byte(`{
			"verifier": "v",
			"state": "s",
			"redirectURI": "http://127.0.0.1/callback",
			"scopes": ["read", "manage_bot"]
		}`), &got)
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		want := ManualSession{
			Verifier:    "v",
			State:       "s",
			RedirectURI: "http://127.0.0.1/callback",
			Scopes:      []Scope{ScopeRead, ScopeWrite},
		}
		data, err := json.Marshal(want)
		if !assert.NoError(t, err) {
			return
		}
		var got ManualSession
		if assert.NoError(t, json.Unmarshal(data, &got)) {
			assert.Equal(t, want, got)
		}
	})
}
