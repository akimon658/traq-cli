package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akimon658/traq-cli/internal/domain/auth"
)

func newTestSessionStore(t *testing.T) auth.SessionStore {
	t.Helper()
	dir := t.TempDir()
	return defaultSessionStore{userConfigDir: func() (string, error) {
		return dir, nil
	}}
}

func testManualSession() auth.ManualSession {
	return auth.ManualSession{
		Verifier:    "verifier-verifier-verifier-verifier-verifier",
		State:       "state-state-state-state-state",
		RedirectURI: auth.ManualRedirectURI,
		Origin:      "https://q.trap.jp",
		ClientID:    "client-id",
		Scopes:      []auth.Scope{auth.ScopeRead},
		CreatedAt:   time.Now(),
	}
}

func TestManualSession(t *testing.T) {
	t.Parallel()

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)
		now := time.Now()

		want := testManualSession()
		path, err := ss.Save(want)
		assert.NoError(t, err)
		assert.True(t, filepath.IsAbs(path))

		loaded, err := ss.Load(now)
		assert.NoError(t, err)
		if got, err := loaded.Take(); assert.NoError(t, err) {
			// JSON 往復で monotonic clock が落ちるため、CreatedAt は時刻として比較する
			assert.WithinDuration(t, want.CreatedAt, got.CreatedAt, 0)
			assert.Equal(t, want.Verifier, got.Verifier)
			assert.Equal(t, want.State, got.State)
			assert.Equal(t, want.RedirectURI, got.RedirectURI)
			assert.Equal(t, want.Origin, got.Origin)
			assert.Equal(t, want.ClientID, got.ClientID)
			assert.Equal(t, want.Scopes, got.Scopes)
		}

		found, err := ss.Delete()
		assert.NoError(t, err)
		assert.True(t, found)

		loaded, err = ss.Load(now)
		assert.NoError(t, err)
		assert.True(t, loaded.IsNone())
	})

	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)

		loaded, err := ss.Load(time.Now())
		assert.NoError(t, err)
		assert.True(t, loaded.IsNone())

		found, err := ss.Delete()
		assert.NoError(t, err)
		assert.False(t, found)
	})

	t.Run("expired", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)

		sess := testManualSession()
		sess.CreatedAt = time.Now().Add(-auth.ManualSessionTTL - time.Minute)
		_, err := ss.Save(sess)
		require.NoError(t, err)

		loaded, err := ss.Load(time.Now())
		assert.NoError(t, err)
		assert.True(t, loaded.IsNone(), "expired session should be removed")

		// 期限切れセッションは Load 時に削除される
		loaded, err = ss.Load(time.Now())
		assert.NoError(t, err)
		assert.True(t, loaded.IsNone())
	})

	t.Run("not yet expired", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)

		sess := testManualSession()
		sess.CreatedAt = time.Now().Add(-auth.ManualSessionTTL + time.Minute)
		_, err := ss.Save(sess)
		require.NoError(t, err)

		loaded, err := ss.Load(time.Now())
		assert.NoError(t, err)
		assert.False(t, loaded.IsNone())
	})

	t.Run("broken file", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)
		path, err := ss.Save(testManualSession())
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, []byte("{broken"), sessionFilePerm))

		_, err = ss.Load(time.Now())
		assert.ErrorContains(t, err, "run 'traq auth login --manual' again")

		loaded, lerr := ss.Load(time.Now())
		assert.NoError(t, lerr)
		assert.True(t, loaded.IsNone(), "broken session should be removed")
	})

	t.Run("unknown scope rejected", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)
		path, err := ss.Save(testManualSession())
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, []byte(`{
			"verifier": "v",
			"state": "s",
			"redirectURI": "http://127.0.0.1/callback",
			"scopes": ["manage_bot"],
			"createdAt": "2026-10-17T10:00:00Z"
		}`), sessionFilePerm))

		_, err = ss.Load(time.Now())
		assert.ErrorContains(t, err, "run 'traq auth login --manual' again")
	})

	t.Run("rejects incomplete", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)

		noVerifier := testManualSession()
		noVerifier.Verifier = ""
		_, err := ss.Save(noVerifier)
		assert.Error(t, err)

		noState := testManualSession()
		noState.State = ""
		_, err = ss.Save(noState)
		assert.Error(t, err)
	})

	t.Run("file perm", func(t *testing.T) {
		t.Parallel()
		ss := newTestSessionStore(t)

		path, err := ss.Save(testManualSession())
		assert.NoError(t, err)
		info, err := os.Stat(path)
		if assert.NoError(t, err) {
			assert.Equal(t, os.FileMode(sessionFilePerm), info.Mode().Perm())
		}
	})
}
